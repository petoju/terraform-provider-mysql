package mysql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceDefaultRoles(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckSkipNotMySQL8(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				SkipFunc: skipIfTiDB,
				Config: testAccDefaultRolesBasic + `
data "mysql_default_roles" "test" {
  depends_on = [mysql_default_roles.test]
}
`,
				Check: testAccRoleEdgeExists("data.mysql_default_roles.test", "default_roles"),
			},
			{
				// mysql_default_roles uses ALTER USER ... DEFAULT ROLE, which TiDB does not support.
				SkipFunc: skipIfNotTiDB,
				Config: testAccRoleGrantsTiDB + `
resource "mysql_sql" "default_role" {
  name       = "default_role"
  create_sql = "SET DEFAULT ROLE 'role1' TO 'jdoe'@'%'"
  delete_sql = "SET DEFAULT ROLE NONE TO 'jdoe'@'%'"
  depends_on = [mysql_sql.grant]
}

data "mysql_default_roles" "test" {
  depends_on = [mysql_sql.default_role]
}
`,
				Check: testAccRoleEdgeExists("data.mysql_default_roles.test", "default_roles"),
			},
		},
	})
}
