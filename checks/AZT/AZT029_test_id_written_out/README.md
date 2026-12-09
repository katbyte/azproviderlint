# AZT029 - a test must not write out a tenant or subscription ID

AZT029 reports a tenant or subscription ID written out in a test's Terraform.

A real ID is somebody's. The test passes only where that tenant or subscription can be reached, and the ID is published with the code. Reading it from `ARM_TENANT_ID` or `ARM_SUBSCRIPTION_ID` is not the answer either: Terraform already knows both.

## Flagged Code

```hcl
resource "azurerm_key_vault" "test" {
  name      = "acctestkv%d"
  tenant_id = "72f988bf-86f1-41af-91ab-2d7cd011db47"
}

resource "azurerm_role_assignment" "test" {
  scope = "/subscriptions/72f988bf-86f1-41af-91ab-2d7cd011db47/resourceGroups/acctestRG-%d"
}
```

## Passing Code

```hcl
data "azurerm_client_config" "current" {}

resource "azurerm_key_vault" "test" {
  name      = "acctestkv%d"
  tenant_id = data.azurerm_client_config.current.tenant_id
}

resource "azurerm_role_assignment" "test" {
  scope = azurerm_resource_group.test.id
}

# any ID will do here, so the one that is nobody's is used
resource "azurerm_thing" "test" {
  partner_tenant_id = "00000000-0000-0000-0000-000000000000"
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Two things are reported:

- a property named `tenant_id` or `subscription_id`, or ending in `_tenant_id` or `_subscription_id`, set to an ID
- a string holding `/subscriptions/<id>`, as a resource ID does

The all-zero ID is allowed in both.

Not reported:

- an ID filled in or worked out, as in `"%s"` or `data.azurerm_client_config.current.tenant_id`
- other IDs, such as `client_id` and `object_id`
- `os.Getenv("ARM_TENANT_ID")` in the Go

## No fix

AZT029 only reports. Take the ID from `data.azurerm_client_config`, or use the all-zero ID.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT029 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT029 - <reason>
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  tenant_id = "72f988bf-86f1-41af-91ab-2d7cd011db47"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
