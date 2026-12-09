# AZT023 - resource groups in a test must have a random part in their name

AZT023 reports an `azurerm_resource_group` in a test's Terraform whose name is written out whole, with nothing filled in at run time.

Tests run side by side, and a failed run can leave its group behind. With a fixed name the second run finds the group already there and fails for a reason that has nothing to do with what it tests.

## Flagged Code

```hcl
resource "azurerm_resource_group" "test" {
  name     = "acctest-rg"
  location = "%s"
}
```

## Passing Code

```hcl
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Only the `name` of `resource "azurerm_resource_group"` is read.

Not reported:

- a name with anything filled in or worked out, as in `"acctestRG-%d"`, `"%s"` or `"rg-${random_integer.test.result}"`. What fills it is not looked at.
- `data "azurerm_resource_group"`, which reads a group and does not make one

## No fix

AZT023 only reports. Add `%d` to the name and fill it with `data.RandomInteger`.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT023 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT023 - <reason>
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "NetworkWatcherRG"
  location = "%s"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
