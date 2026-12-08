# AZT019 - comments in a test's Terraform must start with #

AZT019 reports a comment in a test's Terraform that starts with `//`.

Both work. `#` is the one Terraform's own style uses, and one kind of comment is easier to read and to search for than two.

## Flagged Code

```hcl
// the group everything goes in
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d" // filled in
}
```

## Passing Code

```hcl
# the group everything goes in
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d" # filled in
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

Not reported:

- `//` inside a string, as in a URL
- a `/* */` comment

## Fix

`//` is rewritten as `#`. A Go string written with escapes, in double quotes, is reported but left for a person to change.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT019 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT019 - <reason>
	return fmt.Sprintf(`
// the group everything goes in
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- tflint: [terraform_comment_syntax](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/terraform_comment_syntax.md)
