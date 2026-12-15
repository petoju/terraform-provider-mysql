package mysql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceUsers(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUsersConfigBasic,
				Check: resource.TestCheckTypeSetElemNestedAttrs("data.mysql_users.test", "users.*", map[string]string{
					"user": "tf_ds_users",
					"host": "10.0.%",
				}),
			},
		},
	})
}

const testAccUsersConfigBasic = `
resource "mysql_user" "test" {
  user = "tf_ds_users"
  host = "10.0.%"
}

data "mysql_users" "test" {
  depends_on = [mysql_user.test]
}
`
