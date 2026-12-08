# AZT031 - a key vault in a test with purge protection on must have the shortest retention

AZT031 reports a key vault in a test's Terraform with `purge_protection_enabled = true` and `soft_delete_retention_days` left out or set above 7.

A deleted vault with purge protection cannot be cleared out early. It holds its name, and a place in the quota, until the retention runs out: 90 days by default, 7 at the least.

## Flagged Code

```hcl
resource "azurerm_key_vault" "test" {
  name                     = "acctestkv%d"
  purge_protection_enabled = true
}
```

## Passing Code

```hcl
resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = 7
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Only `azurerm_key_vault` and `azurerm_key_vault_managed_hardware_security_module` are read, and only when `purge_protection_enabled` is written as `true`.

Not reported:

- purge protection that is off, filled in or worked out
- a retention that is filled in or worked out
- other resources with these properties, such as `azurerm_app_configuration`, whose retention is 7 days by default

## Fix

A number above 7 is rewritten as `7`. A missing `soft_delete_retention_days` is reported but left for a person to add, as is a Go string written with escapes.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT031 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT031 - <reason>
	return fmt.Sprintf(`
resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = 90
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
