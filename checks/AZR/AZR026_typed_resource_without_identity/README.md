# AZR026 - a typed resource must have an identity

AZR026 reports a typed resource that has no resource identity.

A resource identity lets a resource be imported by its parts, such as its name and resource group, rather than one long ID. Listing resources is built on it too. azurerm asks for one on every new resource.

This is Terraform's resource identity, not an Azure managed identity.

## Flagged Code

```go
type ThingResource struct{}

var _ sdk.Resource = ThingResource{}
```

```text
ThingResource has no resource identity - add an Identity method that returns its ID type, and set the identity in create and read
```

## Passing Code

```go
type ThingResource struct{}

var _ sdk.ResourceWithIdentity = ThingResource{}

func (r ThingResource) Identity() resourceids.ResourceId {
	return &things.ThingId{}
}
```

## What is checked

Every type with a `Create` method that returns `sdk.ResourceFunc`. It passes when it has an `Identity` method, its own or from a type it is built on.

Not checked: a data source, which has no create; and a resource that is not typed.

Whether create and read then set the identity is for AZR015 and AZR025.

## Fix

None is offered.

A resource whose ID the identity generator cannot handle, such as a composite or hand-written one, cannot have an identity yet. Ignore the report on the line above the type and say so.

## Ignoring Reports

Put `//azignore:AZR026 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 5: Adding Resource Identity (Required)](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-5-adding-resource-identity-required)
- Terraform plugin docs: [Resources - Identity](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/identity)
