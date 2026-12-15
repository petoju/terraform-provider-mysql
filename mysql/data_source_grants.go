package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceGrants() *schema.Resource {
	return &schema.Resource{
		ReadContext: ShowGrants,
		Schema: map[string]*schema.Schema{
			"grants": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user":         {Type: schema.TypeString, Computed: true},
						"host":         {Type: schema.TypeString, Computed: true},
						"object_type":  {Type: schema.TypeString, Computed: true},
						"database":     {Type: schema.TypeString, Computed: true},
						"table":        {Type: schema.TypeString, Computed: true},
						"grant_option": {Type: schema.TypeBool, Computed: true},
						"privileges": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
		},
	}
}

// Routine grants are not in information_schema, so they come from mysql.procs_priv.
const grantsSQL = `
SELECT GRANTEE, NULL, NULL, 'TABLE', '*', '*', PRIVILEGE_TYPE, IS_GRANTABLE = 'YES'
FROM information_schema.USER_PRIVILEGES
WHERE NOT (PRIVILEGE_TYPE = 'USAGE' AND IS_GRANTABLE = 'NO')
UNION ALL
SELECT GRANTEE, NULL, NULL, 'TABLE', TABLE_SCHEMA, '*', PRIVILEGE_TYPE, IS_GRANTABLE = 'YES'
FROM information_schema.SCHEMA_PRIVILEGES
UNION ALL
SELECT GRANTEE, NULL, NULL, 'TABLE', TABLE_SCHEMA, TABLE_NAME, PRIVILEGE_TYPE, IS_GRANTABLE = 'YES'
FROM information_schema.TABLE_PRIVILEGES
UNION ALL
SELECT GRANTEE, NULL, NULL, 'TABLE', TABLE_SCHEMA, TABLE_NAME, CONCAT(PRIVILEGE_TYPE, '(', COLUMN_NAME, ')'), IS_GRANTABLE = 'YES'
FROM information_schema.COLUMN_PRIVILEGES
UNION ALL
SELECT NULL, User, Host, UPPER(Routine_type), Db, Routine_name,
	UPPER(TRIM(BOTH ',' FROM REPLACE(CONCAT(',', Proc_priv, ','), ',Grant,', ','))), FIND_IN_SET('Grant', Proc_priv) > 0
FROM mysql.procs_priv`

type grantKey struct {
	user, host, objectType, database, table string
	grantOption                             bool
}

func ShowGrants(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	db, err := getDatabaseFromMeta(ctx, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	isTiDB, _, _, err := serverTiDB(db)
	if err != nil {
		return diag.FromErr(err)
	}
	if isTiDB {
		return diag.Errorf("mysql_grants is not supported on TiDB")
	}

	log.Printf("[DEBUG] SQL: %s", grantsSQL)

	rows, err := db.QueryContext(ctx, grantsSQL)
	if err != nil {
		return diag.Errorf("failed querying for grants: %v", err)
	}
	defer rows.Close()

	privileges := map[grantKey][]string{}
	for rows.Next() {
		var grantee, user, host sql.NullString
		var key grantKey
		var privilege string

		if err := rows.Scan(&grantee, &user, &host, &key.objectType, &key.database, &key.table, &privilege, &key.grantOption); err != nil {
			return diag.Errorf("failed scanning MySQL rows: %v", err)
		}

		key.user, key.host = user.String, host.String
		if grantee.Valid {
			if key.user, key.host, err = parseGrantee(grantee.String); err != nil {
				return diag.FromErr(err)
			}
		}

		list := []string{privilege}
		if key.objectType != "TABLE" {
			list = strings.Split(privilege, ",")
		}
		privileges[key] = append(privileges[key], list...)
	}
	if err := rows.Err(); err != nil {
		return diag.Errorf("failed reading grants: %v", err)
	}

	keys := make([]grantKey, 0, len(privileges))
	for key := range privileges {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.user != b.user {
			return a.user < b.user
		}
		if a.host != b.host {
			return a.host < b.host
		}
		if a.objectType != b.objectType {
			return a.objectType < b.objectType
		}
		if a.database != b.database {
			return a.database < b.database
		}
		if a.table != b.table {
			return a.table < b.table
		}
		return !a.grantOption && b.grantOption
	})

	grants := make([]map[string]interface{}, 0, len(keys))
	for _, key := range keys {
		var list []string
		for _, p := range privileges[key] {
			if p != "" {
				list = append(list, p)
			}
		}
		sort.Strings(list)

		grants = append(grants, map[string]interface{}{
			"user":         key.user,
			"host":         key.host,
			"object_type":  key.objectType,
			"database":     key.database,
			"table":        key.table,
			"grant_option": key.grantOption,
			"privileges":   list,
		})
	}

	if err := d.Set("grants", grants); err != nil {
		return diag.Errorf("failed setting grants field: %v", err)
	}

	d.SetId(id.UniqueId())

	return nil
}

// parseGrantee splits an information_schema GRANTEE such as 'user'@'host'. The
// server does not escape apostrophes inside the quotes.
func parseGrantee(grantee string) (string, string, error) {
	i := strings.LastIndex(grantee, "'@'")
	if i < 1 || grantee[0] != '\'' || grantee[len(grantee)-1] != '\'' {
		return "", "", fmt.Errorf("unexpected grantee %q", grantee)
	}

	return grantee[1:i], grantee[i+3 : len(grantee)-1], nil
}
