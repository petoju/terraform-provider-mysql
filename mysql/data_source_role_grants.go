package mysql

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceRoleGrants() *schema.Resource {
	return &schema.Resource{
		ReadContext: ShowRoleGrants,
		Schema: map[string]*schema.Schema{
			"role_grants": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user":      {Type: schema.TypeString, Computed: true},
						"host":      {Type: schema.TypeString, Computed: true},
						"role":      {Type: schema.TypeString, Computed: true},
						"role_host": {Type: schema.TypeString, Computed: true},
					},
				},
			},
		},
	}
}

func ShowRoleGrants(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	db, err := getDatabaseFromMeta(ctx, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	isMariaDB, err := serverMariaDB(db)
	if err != nil {
		return diag.FromErr(err)
	}

	sql := "SELECT TO_USER, TO_HOST, FROM_USER, FROM_HOST FROM mysql.role_edges ORDER BY TO_USER, TO_HOST, FROM_USER, FROM_HOST"
	if isMariaDB {
		sql = "SELECT User, Host, Role, '' FROM mysql.roles_mapping ORDER BY User, Host, Role"
	} else if err := checkDefaultRolesSupport(ctx, meta); err != nil {
		return diag.Errorf("cannot read role grants: %v", err)
	}

	log.Printf("[DEBUG] SQL: %s", sql)

	rows, err := db.QueryContext(ctx, sql)
	if err != nil {
		return diag.Errorf("failed querying for role grants: %v", err)
	}
	defer rows.Close()

	var roleGrants []map[string]interface{}
	for rows.Next() {
		var user, host, role, roleHost string

		if err := rows.Scan(&user, &host, &role, &roleHost); err != nil {
			return diag.Errorf("failed scanning MySQL rows: %v", err)
		}

		roleGrants = append(roleGrants, map[string]interface{}{
			"user":      user,
			"host":      host,
			"role":      role,
			"role_host": roleHost,
		})
	}

	if err := rows.Err(); err != nil {
		return diag.Errorf("failed reading role grants: %v", err)
	}

	if err := d.Set("role_grants", roleGrants); err != nil {
		return diag.Errorf("failed setting role_grants field: %v", err)
	}

	d.SetId(id.UniqueId())

	return nil
}
