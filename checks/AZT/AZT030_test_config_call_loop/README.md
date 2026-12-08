# AZT030 - test config functions must not call each other for ever

AZT030 reports the functions a test builds its Terraform with when they call each other in a loop.

Go compiles it and no other check sees it: staticcheck only reports a function that calls itself. Nothing happens until a test that uses one of them is run, and then it crashes.

## Flagged Code

```go
func (r ThingResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, r.basic(data), data.RandomInteger)
}

func (r ThingResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "test" {
  name = "acctest-%d"
}
`, r.template(data), data.RandomInteger)
}
```

## Passing Code

```go
func (r ThingResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, data.RandomInteger)
}
```

## What is looked at

Functions in `_test.go` files that return a string and have no `if`, `switch`, loop, `&&` or `||` in them, so every call they make happens every time. A loop of two or more such functions in the same package is reported once, in the one that comes first.

Not reported:

- a function that calls itself, which staticcheck reports
- a loop through a function that can decide not to make the call
- a loop through another package

## No fix

AZT030 only reports. Take out the call that closes the loop.

## Ignoring Reports

Put `//azignore:AZT030 - <reason>` at the end of the line, or on the line above it. The reason is required.

```go
`, r.basic(data), data.RandomInteger) //azignore:AZT030 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
