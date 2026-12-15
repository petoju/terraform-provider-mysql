---
layout: "mysql"
page_title: "MySQL: mysql_role_grants"
sidebar_current: "docs-mysql-datasource-role-grants"
description: |-
  Gets the role grants on a MySQL server.
---

# Data Source: mysql\_role\_grants

The ``mysql_role_grants`` gets the roles granted to accounts on a MySQL 8.0+ or MariaDB server.

## Example Usage

```hcl
data "mysql_role_grants" "all" {}
```

## Argument Reference

This data source has no arguments.

## Attributes Reference

The following attributes are exported:

* `role_grants` - The list of role grants, each with:
  * `user` - The user or role the role is granted to.
  * `host` - Its host.
  * `role` - The granted role.
  * `role_host` - The role's host. Empty on MariaDB.
