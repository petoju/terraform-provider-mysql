---
layout: "mysql"
page_title: "MySQL: mysql_users"
sidebar_current: "docs-mysql-datasource-users"
description: |-
  Gets the accounts on a MySQL server.
---

# Data Source: mysql\_users

The ``mysql_users`` gets every account on a MySQL server, roles included.

## Example Usage

```hcl
data "mysql_users" "all" {}
```

## Argument Reference

This data source has no arguments.

## Attributes Reference

The following attributes are exported:

* `users` - The list of accounts, each with:
  * `user` - The user or role name.
  * `host` - The host.
