# AZR025 - the read of a resource with an identity must set the identity

AZR025 reports the read of a resource that has a resource identity and never sets it.

A resource already in state when the identity was added only gets one the next time it is read. And Terraform fails a read that leaves a declared identity unset.

This is Terraform's resource identity, not an Azure managed identity.

## Flagged Code

```go
func (r ThingResource) Identity() resourceids.ResourceId {
	return &things.ThingId{}
}

func (r ThingResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			// ...
			return metadata.Encode(&state)
		},
	}
}
```

```text
this resource has an identity that its read never sets - call pluginsdk.SetResourceIdentityData(metadata.ResourceData, id)
```

## Passing Code

```go
if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
	return err
}

return metadata.Encode(&state)
```

## What is checked

The read of a typed resource with an `Identity` method, and of a plugin SDK resource that sets `Identity`.

It passes when it, or a function of the same package it uses, calls `SetResourceIdentityData`.

The create is AZR015's to check.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR025 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Resource Identity: Adding Resource Identity](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-resource-identity.md#adding-resource-identity)
- Terraform plugin docs: [Resources - Identity: Writing Identity](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/identity#writing-identity)
