# AZT030 - a map in a test's Terraform must not set the same key twice

AZT030 reports a map in a test's Terraform that sets the same key twice.

Terraform takes the last one and says nothing. The first value is never sent, so the test is not testing what it reads as testing.

## Flagged Code

```hcl
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "test"
    cost_center = "a"
    environment = "production"
  }
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "production"
    cost_center = "a"
  }
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Each map written with `{ }` is read on its own, and a key counts the same with or without quotes. The second of the two is reported.

Not reported:

- a key filled in or worked out, as in `"%s"` or `(var.name)`
- the same key in two different maps, one inside the other or not

## No fix

AZT030 only reports. Take one of the two out.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT030 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT030 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "test"
    environment = "production"
  }
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
