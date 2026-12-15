package mysql

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceUsers() *schema.Resource {
	return &schema.Resource{
		ReadContext: ShowUsers,
		Schema: map[string]*schema.Schema{
			"users": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user": {Type: schema.TypeString, Computed: true},
						"host": {Type: schema.TypeString, Computed: true},
					},
				},
			},
		},
	}
}

func ShowUsers(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	db, err := getDatabaseFromMeta(ctx, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	sql := "SELECT User, Host FROM mysql.user ORDER BY User, Host"

	log.Printf("[DEBUG] SQL: %s", sql)

	rows, err := db.QueryContext(ctx, sql)
	if err != nil {
		return diag.Errorf("failed querying for users: %v", err)
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var user, host string

		if err := rows.Scan(&user, &host); err != nil {
			return diag.Errorf("failed scanning MySQL rows: %v", err)
		}

		users = append(users, map[string]interface{}{"user": user, "host": host})
	}

	if err := rows.Err(); err != nil {
		return diag.Errorf("failed reading users: %v", err)
	}

	if err := d.Set("users", users); err != nil {
		return diag.Errorf("failed setting users field: %v", err)
	}

	d.SetId(id.UniqueId())

	return nil
}
