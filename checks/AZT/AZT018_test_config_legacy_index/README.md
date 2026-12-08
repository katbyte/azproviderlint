# AZT018 - a test's Terraform must write an index in brackets

AZT018 reports `list.0.id` in a test's Terraform where `list[0].id` is meant.

The dot is how an index was written before Terraform 0.12. It reads as a property named `0`, and Terraform's own style and formatter use brackets.

## Flagged Code

```hcl
resource "azurerm_thing" "test" {
  subnet_id = azurerm_virtual_network.test.subnet.0.id
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test" {
  subnet_id = azurerm_virtual_network.test.subnet[0].id
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

An index inside the `${ }` of a string is reported too. A number such as `1.0` is not an index.

## Fix

`.0` is rewritten as `[0]`. A Go string written with escapes, in double quotes, is reported but left for a person to change.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT018 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT018 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  subnet_id = azurerm_virtual_network.test.subnet.0.id
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- tflint: [terraform_deprecated_index](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/terraform_deprecated_index.md)
