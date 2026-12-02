# AZS036 - a deprecated property's model field must be tagged removedInNextMajorVersion

AZS036 reports the field of a typed resource's model that holds a deprecated property and is not tagged `removedInNextMajorVersion`.

A deprecated property leaves the schema in the next major version. The tag is what tells the provider to stop decoding the field then. Without it, the field is asked for a property that no longer exists, and every plan fails.

## Flagged Code

```go
type ThingModel struct {
	Name               string `tfschema:"name"`
	EnableCompression  bool   `tfschema:"enable_compression"`
	CompressionEnabled bool   `tfschema:"compression_enabled"`
}
```

```go
if !features.FivePointOh() {
	args["enable_compression"] = &pluginsdk.Schema{
		Type:       pluginsdk.TypeBool,
		Optional:   true,
		Deprecated: "`enable_compression` has been deprecated in favour of `compression_enabled` and will be removed in v5.0 of the AzureRM Provider",
	}
}
```

```text
"enable_compression" is deprecated, so its field must be tagged removedInNextMajorVersion - without it the field is still decoded once the property is gone
```

## Passing Code

```go
type ThingModel struct {
	Name               string `tfschema:"name"`
	EnableCompression  bool   `tfschema:"enable_compression,removedInNextMajorVersion"`
	CompressionEnabled bool   `tfschema:"compression_enabled"`
}
```

## What is checked

For each typed resource, the properties with `Deprecated` set in what its `Arguments` method gives, at any depth, and in the functions of the same package that it uses.

Its model is the struct its `ModelObject` method writes out, with the structs its fields hold for blocks. A field there tagged for a deprecated property must have `removedInNextMajorVersion` in its tag.

Not checked: a resource that is not typed, which has no model; and state migrations.

## Fix

The tag is added.

## Ignoring Reports

Put `//azignore:AZS036 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Extending a Resource: Renaming and Deprecating a Property](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-fields-to-resource.md#renaming-and-deprecating-a-property)
