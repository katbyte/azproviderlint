# AZR019 - every property the user sets must be ForceNew or handled in update

AZR019 reports a property that can be changed in place but that the resource's update never looks at.

A property without `ForceNew` is planned as a change in place. If the update does nothing with it, the apply succeeds, nothing is sent, and the next plan shows the same change again.

## Flagged Code

```go
"size": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

```go
func (r ThingResource) Update() sdk.ResourceFunc {
	// ... nothing here reads size
}
```

```text
"size" can be changed in place but update never looks at it - handle it there, or set ForceNew
```

## Passing Code

```go
if metadata.ResourceData.HasChange("size") {
	payload.Properties.Size = pointer.To(config.Size)
}
```

Or, where the API cannot change it:

```go
"size": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
	ForceNew: true,
},
```

## What is checked

Each `Required` or `Optional` property at the top level of a resource that has an update, typed or not.

The update looks at a property when it, or a function of the same package it uses, names the property in text (`"size"`, or a path such as `"settings.0.depth"`) or reads the field of a typed model tagged for it. Any mention counts; whether the value reaches the API is not followed.

Not reported:

- a `ForceNew` property, or one whose `ForceNew` is not written as a plain `true` or `false`
- a computed-only property
- a property inside a block, or one that is not written out in the schema, such as `commonschema.Tags()`
- a resource with no update, which the plugin SDK refuses itself

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR019 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
- Terraform plugin docs: [Schema Behaviors: ForceNew](https://developer.hashicorp.com/terraform/plugin/sdkv2/schemas/schema-behaviors#forcenew)
