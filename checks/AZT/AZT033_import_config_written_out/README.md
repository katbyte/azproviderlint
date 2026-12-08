# AZT033 - an import config must take its values from the first resource

AZT033 reports a resource labelled `import` in a test's Terraform that writes a value out again.

The import test makes the same resource a second time and expects to be refused. A value written out twice can drift, and once the two differ the test is no longer making the same resource.

## Flagged Code

```hcl
%s

resource "azurerm_thing" "import" {
  name                = "acctest-%d"
  resource_group_name = azurerm_thing.test.resource_group_name
  sku                 = "Standard"
}
```

## Passing Code

```hcl
%s

resource "azurerm_thing" "import" {
  name                = azurerm_thing.test.name
  resource_group_name = azurerm_thing.test.resource_group_name
  sku                 = azurerm_thing.test.sku
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses, along with the same-package configs it includes with a `%s` on a line of its own. A `resource` block labelled `import` is read when a resource of the same kind with another label can be found. Each of its properties that refers to nothing in the Terraform is reported: a string, a number, a list of them, or a value filled in from the Go.

Not reported:

- a value that refers to anything, the first resource or not, as in `azurerm_resource_group.test.name`
- nested blocks, which are often easier to read written out
- `count`, `for_each`, `provider` and `depends_on`
- an import block whose first resource cannot be found

## No fix

AZT033 only reports. Take the value from the first resource.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT033 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT033 - <reason>
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "import" {
  name = "acctest-%d"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
