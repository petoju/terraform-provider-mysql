package mysql

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataSourceRoleGrants(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckSkipNotMySQL8(t)
		},
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				SkipFunc: skipIfTiDB,
				Config: testAccRoleGrantsBasic + `
data "mysql_role_grants" "test" {
  depends_on = [mysql_grant.test]
}
`,
				Check: testAccRoleEdgeExists("data.mysql_role_grants.test", "role_grants"),
			},
			{
				SkipFunc: skipIfNotTiDB,
				Config: testAccRoleGrantsTiDB + `
data "mysql_role_grants" "test" {
  depends_on = [mysql_sql.grant]
}
`,
				Check: testAccRoleEdgeExists("data.mysql_role_grants.test", "role_grants"),
			},
		},
	})
}

// testAccRoleGrantsBasic grants role1 to jdoe@%, as in testAccDefaultRolesBasic.
const testAccRoleGrantsBasic = `
resource "mysql_role" "role1" {
  name = "role1"
}

resource "mysql_user" "test" {
  user = "jdoe"
  host = "%"
}

resource "mysql_grant" "test" {
  user     = mysql_user.test.user
  host     = mysql_user.test.host
  database = ""
  roles    = [mysql_role.role1.name]
}
`

// testAccRoleGrantsTiDB is testAccRoleGrantsBasic in plain SQL: mysql_grant does not
// handle roles on TiDB.
const testAccRoleGrantsTiDB = `
resource "mysql_sql" "role" {
  name       = "role"
  create_sql = "CREATE ROLE 'role1'"
  delete_sql = "DROP ROLE 'role1'"
}

resource "mysql_sql" "user" {
  name       = "user"
  create_sql = "CREATE USER 'jdoe'@'%'"
  delete_sql = "DROP USER 'jdoe'@'%'"
}

resource "mysql_sql" "grant" {
  name       = "grant"
  create_sql = "GRANT 'role1' TO 'jdoe'@'%'"
  delete_sql = "REVOKE 'role1' FROM 'jdoe'@'%'"
  depends_on = [mysql_sql.role, mysql_sql.user]
}
`

func skipIfTiDB() (bool, error) {
	db, err := connectToMySQL(context.Background(), testAccProvider.Meta().(*MySQLConfiguration))
	if err != nil {
		return false, err
	}

	isTiDB, _, _, err := serverTiDB(db)
	return isTiDB, err
}

func skipIfNotTiDB() (bool, error) {
	isTiDB, err := skipIfTiDB()
	return !isTiDB, err
}

// testAccRoleEdgeExists checks for jdoe@% and role1.
func testAccRoleEdgeExists(rn, attr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		isMariaDB, err := skipIfMariaDB()
		if err != nil {
			return err
		}

		roleHost := "%"
		if isMariaDB {
			roleHost = ""
		}

		rs, ok := s.RootModule().Resources[rn]
		if !ok {
			return fmt.Errorf("resource not found: %s", rn)
		}

		a := rs.Primary.Attributes
		for i := 0; ; i++ {
			prefix := fmt.Sprintf("%s.%d.", attr, i)
			user, ok := a[prefix+"user"]
			if !ok {
				return fmt.Errorf("%s: no %s entry for jdoe@%% and role1", rn, attr)
			}
			if user != "jdoe" || a[prefix+"host"] != "%" || a[prefix+"role"] != "role1" {
				continue
			}
			if got := a[prefix+"role_host"]; got != roleHost {
				return fmt.Errorf("%s: role_host is %q, want %q", rn, got, roleHost)
			}
			return nil
		}
	}
}
