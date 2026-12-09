# AZT032 - depends_on in a test must not name something the resource already refers to

AZT032 reports a `depends_on` entry in a test's Terraform that names something the same resource already refers to.

A reference is enough for Terraform to do the two in order. The extra entry adds nothing, and it reads as though there were a hidden reason for it, so it gets copied.

## Flagged Code

```hcl
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name

  depends_on = [azurerm_resource_group.test]
}
```

## Passing Code

```hcl
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name

  depends_on = [azurerm_role_assignment.test]
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Each entry of a `resource` block's `depends_on` is compared with what the rest of the block refers to, nested blocks included.

Not reported:

- an entry the resource only reaches through another resource
- `depends_on` in a `data` or `module` block, where it also changes when things are read
- an entry written in quotes, which is AZT021's

## No fix

AZT032 only reports. Take the entry out, and the `depends_on` with it when it was the only one.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT032 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT032 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name

  depends_on = [azurerm_resource_group.test]
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
