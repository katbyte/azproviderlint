# AZT016 - a test must not write out a region

AZT016 reports `location = "westus"` and the like in a test's Terraform, and a location filled in with a region typed out in the Go.

The regions the tests run in are a setting, so they can be moved when a region runs out of quota or a subscription is not allowed in it. A test with its own region ignores the setting and fails there, for a reason that has nothing to do with the resource.

## Flagged Code

```go
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "westus"
}
`, data.RandomInteger)
```

A region passed in from the Go is written out all the same:

```go
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, data.RandomInteger, "westus")
```

## Passing Code

```go
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, data.RandomInteger, data.Locations.Primary)
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. A `%d` or `%s` filled in at run time is kept as a placeholder, so a value with one in it is not known and is left alone.

Only a property named `location` is looked at, in a resource or in a block inside one. Not reported:

- `location = "global"`, in any case, which is where resources that live in no region are put
- a location filled in with anything but a typed-out string or a constant, or taken from another resource
- other properties, such as `data_location = "United States"`, which hold things that are not regions

## No fix

AZT016 only reports. Fill the location in from `data.Locations.Primary`, `Secondary` or `Ternary`. Where a service is offered in one region only, ignore the report and say so.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT016 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT016 - <reason>
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "westcentralus"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
