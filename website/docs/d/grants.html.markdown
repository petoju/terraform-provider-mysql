---
layout: "mysql"
page_title: "MySQL: mysql_grants"
sidebar_current: "docs-mysql-datasource-grants"
description: |-
  Gets the grants on a MySQL server.
---

# Data Source: mysql\_grants

The ``mysql_grants`` gets the global, database, table, column and routine grants
on a MySQL server, one entry per account, object and grant option.

It does not include `PROXY` grants, roles granted to accounts (see
`mysql_role_grants`) or partial revokes. An account with a global privilege that
is partially revoked on one database still shows the global privilege, so the
output lists what was granted, not the account's effective access.

TiDB is not supported: its `information_schema` has no database, table or column
privileges.

## Example Usage

```hcl
data "mysql_grants" "all" {}
```

## Argument Reference

This data source has no arguments.

## Attributes Reference

The following attributes are exported:

* `grants` - The list of grants, each with:
  * `user` - The user or role name.
  * `host` - The host.
  * `object_type` - `TABLE`, `PROCEDURE` or `FUNCTION`.
  * `database` - The database, or `*` for global grants.
  * `table` - The table or routine, or `*` for global and database grants.
  * `privileges` - The privileges. Column privileges look like `SELECT(column)`.
  * `grant_option` - Whether these privileges have `WITH GRANT OPTION`.
