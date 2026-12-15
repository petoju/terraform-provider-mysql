package mysql

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceDefaultRoles() *schema.Resource {
	return &schema.Resource{
		ReadContext: ShowDefaultRoles,
		Schema: map[string]*schema.Schema{
			"default_roles": {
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

func ShowDefaultRoles(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	db, err := getDatabaseFromMeta(ctx, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	isMariaDB, err := serverMariaDB(db)
	if err != nil {
		return diag.FromErr(err)
	}

	sql := "SELECT USER, HOST, DEFAULT_ROLE_USER, DEFAULT_ROLE_HOST FROM mysql.default_roles ORDER BY USER, HOST, DEFAULT_ROLE_USER, DEFAULT_ROLE_HOST"
	if isMariaDB {
		sql = "SELECT User, Host, default_role, '' FROM mysql.user WHERE default_role <> '' ORDER BY User, Host"
	} else if err := checkDefaultRolesSupport(ctx, meta); err != nil {
		return diag.Errorf("cannot read default roles: %v", err)
	}

	log.Printf("[DEBUG] SQL: %s", sql)

	rows, err := db.QueryContext(ctx, sql)
	if err != nil {
		return diag.Errorf("failed querying for default roles: %v", err)
	}
	defer rows.Close()

	var defaultRoles []map[string]interface{}
	for rows.Next() {
		var user, host, role, roleHost string

		if err := rows.Scan(&user, &host, &role, &roleHost); err != nil {
			return diag.Errorf("failed scanning MySQL rows: %v", err)
		}

		defaultRoles = append(defaultRoles, map[string]interface{}{
			"user":      user,
			"host":      host,
			"role":      role,
			"role_host": roleHost,
		})
	}

	if err := rows.Err(); err != nil {
		return diag.Errorf("failed reading default roles: %v", err)
	}

	if err := d.Set("default_roles", defaultRoles); err != nil {
		return diag.Errorf("failed setting default_roles field: %v", err)
	}

	d.SetId(id.UniqueId())

	return nil
}
