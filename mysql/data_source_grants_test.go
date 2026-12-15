package mysql

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceGrants(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckSkipTiDB(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGrantsConfigBasic,
				Check: resource.TestCheckTypeSetElemNestedAttrs("data.mysql_grants.test", "grants.*", map[string]string{
					"user":         "tf_ds@grants",
					"host":         "10.0.%",
					"object_type":  "TABLE",
					"database":     "tf_ds_grants",
					"table":        "*",
					"grant_option": "false",
					"privileges.#": "2",
					"privileges.0": "INSERT",
					"privileges.1": "SELECT",
				}),
			},
		},
	})
}

func TestAccDataSourceGrants_tidb(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckSkipNotTiDB(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "mysql_grants" "test" {}`,
				ExpectError: regexp.MustCompile("mysql_grants is not supported on TiDB"),
			},
		},
	})
}

const testAccGrantsConfigBasic = `
resource "mysql_database" "test" {
  name = "tf_ds_grants"
}

resource "mysql_user" "test" {
  user = "tf_ds@grants"
  host = "10.0.%"
}

resource "mysql_grant" "test" {
  user       = mysql_user.test.user
  host       = mysql_user.test.host
  database   = mysql_database.test.name
  privileges = ["SELECT", "INSERT"]
}

data "mysql_grants" "test" {
  depends_on = [mysql_grant.test]
}
`
