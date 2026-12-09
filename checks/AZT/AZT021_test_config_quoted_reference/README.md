# AZT021 - a test's Terraform must not write a reference in quotes

AZT021 reports a reference written in quotes in `depends_on`, `provider`, `ignore_changes` or `replace_triggered_by`.

These four name something: a resource, a provider or a property. Before Terraform 0.12 the name went in quotes. Since then it does not, and Terraform warns about the quotes.

## Flagged Code

```hcl
resource "azurerm_thing" "test" {
  depends_on = ["azurerm_thing.other"]

  lifecycle {
    ignore_changes = ["cidrs"]
  }
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test" {
  depends_on = [azurerm_thing.other]

  lifecycle {
    ignore_changes = [cidrs]
  }
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

`depends_on` and `provider` are looked at in a resource, data source, module or output, and `ignore_changes` and `replace_triggered_by` in its `lifecycle` block. A property of the same name deeper in a resource is the resource's own and is left alone.

## Fix

The quotes are taken off. Two cases are reported but left for a person to change: a name that cannot be written as it is without quotes, and a Go string written with escapes, in double quotes.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT021 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT021 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  lifecycle {
    ignore_changes = ["cidrs"]
  }
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
