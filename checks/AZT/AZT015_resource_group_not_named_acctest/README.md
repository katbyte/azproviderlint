# AZT015 - resource groups in a test must be named acctest

AZT015 reports an `azurerm_resource_group` in a test's Terraform whose name does not start with `acctest`.

A test that fails part way leaves its resources in the subscription. They are cleaned up by name, and only groups named `acctest...` are found. A group named anything else stays, and is paid for, until someone notices it.

## Flagged Code

```hcl
resource "azurerm_resource_group" "test" {
  name     = "example-resources-%d"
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

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

The name is compared without regard to case, up to the first part filled in at run time. Not reported:

- a name that starts with a placeholder, as in `"%s"`, or is worked out, as in `local.name`
- a name too short to tell, as in `"acc%s"`
- `data "azurerm_resource_group"`, which reads a group and does not make one

## No fix

AZT015 only reports. Rename the group.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT015 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT015 - <reason>
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "example-%d"
  location = "%s"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
