# AZT020 - names in a test's Terraform must be snake_case

AZT020 reports a resource, data source, variable, output, module or local in a test's Terraform whose name is not snake_case.

Terraform's own style names things in lower case with underscores between words. Tests are what people copy from, so a name such as `test-2` or `Test` in one ends up in someone's own Terraform.

## Flagged Code

```hcl
resource "azurerm_thing" "test-2" {
  name = "acctest-%d"
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test_2" {
  name = "acctest-%d"
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

A name is snake_case when it starts with a lower case letter and holds only lower case letters and digits, in words joined by one underscore: `test`, `test2`, `second_one`.

A name with a part filled in at run time, as in `"test%d"`, is not reported.

## No fix

AZT020 only reports. Renaming means changing every place the name is used, in the Terraform and in the test's checks.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT020 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT020 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "Test" {
  name = "acctest-%d"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- tflint: [terraform_naming_convention](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/terraform_naming_convention.md)
