# AZT017 - a test's Terraform must not wrap a lone expression in quotes

AZT017 reports `"${x}"` in a test's Terraform where `x` would do.

Before Terraform 0.12 every expression had to be written inside `"${ }"`. Since then it has not, and Terraform warns about a string that holds one expression and nothing else. Tests are what people copy from, so the old form spreads.

## Flagged Code

```hcl
resource "azurerm_thing" "test" {
  resource_group_name = "${azurerm_resource_group.test.name}"
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test" {
  resource_group_name = azurerm_resource_group.test.name
  full_name           = "${azurerm_resource_group.test.name}-thing"
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

Not reported:

- a string with anything beside the one expression in it, as in `"${local.a}-suffix"` or `"${local.a}${local.b}"`
- the key of a map, as in `{ "${local.key}" = "a" }`, where the quotes are what make it worked out

## Fix

The quotes and braces are taken off. A Go string written with escapes, in double quotes, is reported but left for a person to change.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT017 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT017 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "${local.name}"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- tflint: [terraform_deprecated_interpolation](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/terraform_deprecated_interpolation.md)
