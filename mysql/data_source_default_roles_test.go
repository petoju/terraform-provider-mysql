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
				Config: testAccDefaultRolesBasic + `
data "mysql_default_roles" "test" {
  depends_on = [mysql_default_roles.test]
}
`,
				Check: testAccRoleEdgeExists("data.mysql_default_roles.test", "default_roles"),
			},
		},
	})
}
