# AZT024 - a test must not write out an expiry date

AZT024 reports a date written out in a test's Terraform for a property that says when something ends or expires.

The date passes one day. From then on the service turns the request down and the test fails, though nothing about the resource changed.

## Flagged Code

```hcl
resource "azurerm_storage_account_sas" "test" {
  start  = "2024-01-01"
  expiry = "2026-12-31"
}
```

## Passing Code

```go
	expiry := time.Now().AddDate(0, 1, 0).Format("2006-01-02")

	return fmt.Sprintf(`
resource "azurerm_storage_account_sas" "test" {
  start  = "2024-01-01"
  expiry = "%s"
}
`, expiry)
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A property is read when its name has `expir` in it, is `end`, or starts with `end_date`, `end_time` or `not_after`. Its value is reported when it is a plain string that starts with a date, `2026-12-31`, with or without a time after it.

Not reported:

- a date filled in or worked out, as in `"%s"` or `timeadd(timestamp(), "24h")`
- a date something starts on, which only gets further in the past
- a length of time, as in `expiry = "P30D"`

## No fix

AZT024 only reports. Work the date out from today in the Go and fill it in.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT024 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT024 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name            = "acctest-%d"
  expiration_date = "2020-01-01T00:00:00Z"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
