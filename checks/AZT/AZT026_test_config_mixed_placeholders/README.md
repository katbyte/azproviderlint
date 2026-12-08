# AZT026 - a test's Terraform must not use a plain placeholder after a numbered one

AZT026 reports a plain placeholder such as `%d` that comes after a numbered one such as `%[1]d` in a test's Terraform.

A plain placeholder after `%[1]d` takes the second value, not the next one nobody has used. When both values are of the same kind nothing complains: the wrong one is filled in and the test runs with it.

## Flagged Code

```go
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_thing" "test" {
  name = "acctest-%d"
}
`, data.RandomInteger, data.Locations.Primary, data.RandomInteger)
```

Here `acctest-%d` is filled with the location.

## Passing Code

```go
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_thing" "test" {
  name = "acctest-%[1]d"
}
`, data.RandomInteger, data.Locations.Primary)
```

## What is looked at

Every string in a `_test.go` file that holds Terraform, parses, and is the format of a `fmt.Sprintf`. One report is made for each string, at the first plain placeholder after a numbered one.

Not reported:

- plain placeholders before the first numbered one, which are filled in order as usual
- a string with only plain placeholders, or only numbered ones

## No fix

AZT026 only reports. Number every placeholder in the string, or none.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT026 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT026 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name  = "acctest-%[1]d"
  other = "acctest-%d"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
