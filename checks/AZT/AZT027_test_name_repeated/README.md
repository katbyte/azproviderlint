# AZT027 - a test's Terraform must refer to a resource, not repeat its name

AZT027 reports a test's Terraform that types out the name of a resource it makes where it could refer to the resource.

Terraform works out what to make first from what refers to what. A name typed out again tells it nothing, so it may read a data source, or make a resource, before the thing it needs is there. Such a test passes on some runs and fails on others.

## Flagged Code

```hcl
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = "acctestRG-%d"
}

data "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = azurerm_resource_group.test.name
}
```

## Passing Code

```hcl
resource "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = azurerm_resource_group.test.name
}

data "azurerm_storage_account" "test" {
  name                = azurerm_storage_account.test.name
  resource_group_name = azurerm_storage_account.test.resource_group_name
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses, along with the same-package configs it includes with a `%s` on a line of its own. Two things are reported:

- the `name` of a data source, when the config makes a resource of the same kind with that name
- a property named `<kind>_name`, such as `resource_group_name`, when the config makes a resource whose kind ends in `<kind>` with that name

Two names are the same when they are written the same and every placeholder in them is filled with the same Go value.

Not reported:

- a name whose placeholders cannot be followed to a Go value
- a name that matches no resource in the config

## No fix

AZT027 only reports. Write the reference in place of the name.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT027 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT027 - <reason>
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

data "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
