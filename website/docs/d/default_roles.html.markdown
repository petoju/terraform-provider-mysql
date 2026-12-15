---
layout: "mysql"
page_title: "MySQL: mysql_default_roles"
sidebar_current: "docs-mysql-datasource-default-roles"
description: |-
  Gets the default roles on a MySQL server.
---

# Data Source: mysql\_default\_roles

The ``mysql_default_roles`` gets the default roles of accounts on a MySQL 8.0+ or MariaDB server.

## Example Usage

```hcl
data "mysql_default_roles" "all" {}
```

## Argument Reference

This data source has no arguments.

## Attributes Reference

The following attributes are exported:

* `default_roles` - The list of default roles, each with:
  * `user` - The user or role.
  * `host` - Its host.
  * `role` - The default role.
  * `role_host` - The role's host. Empty on MariaDB.
