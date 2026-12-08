# AZT025 - email addresses in a test must be at example.com

AZT025 reports an email address in a test's Terraform at a domain other than the ones kept for examples.

`email.com`, `test.com` and `xyz.com` all belong to someone. A test makes real resources, and some of them send mail: an alert, a welcome, a budget warning. `example.com` is kept for this and goes nowhere.

## Flagged Code

```hcl
resource "azurerm_api_management" "test" {
  publisher_email = "pub1@email.com"
}
```

## Passing Code

```hcl
resource "azurerm_api_management" "test" {
  publisher_email = "pub1@example.com"
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A string is read when the whole of it is one address. The part before the `@` may be filled in at run time; the domain may not.

Allowed: `example.com`, `example.org`, `example.net` and anything under them, and names ending in `.example`, `.test`, `.invalid` or `.localhost`.

Not reported:

- an address inside a longer string, such as a connection string or a list joined with commas
- a domain filled in at run time, as in `"admin@%s"`

## Fix

The domain is rewritten as `example.com`. A Go string written with escapes, in double quotes, is reported but left for a person to change.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT025 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT025 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name  = "acctest-%d"
  owner = "admin@contoso.onmicrosoft.com"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
