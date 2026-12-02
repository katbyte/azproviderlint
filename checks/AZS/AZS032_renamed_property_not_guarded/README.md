# AZS032 - a renamed property and its old name must each conflict with the other and both be computed

AZS032 reports a property that has been renamed, where its old and new names are not both `Computed`, or do not each conflict with the other.

Until the old name is removed a config may use either. Without `Computed`, the one left out shows a change on every plan. Without the conflict, a config can set both to different values.

## Flagged Code

```go
"enable_backup": {
	Type:       pluginsdk.TypeBool,
	Optional:   true,
	Deprecated: "`enable_backup` has been deprecated in favour of `backup_enabled` and will be removed in v5.0 of the AzureRM Provider",
},

"backup_enabled": {
	Type:     pluginsdk.TypeBool,
	Optional: true,
},
```

```text
deprecated `enable_backup` is replaced by `backup_enabled`, so until it is removed it must be Computed and set ConflictsWith to `backup_enabled`
`backup_enabled` replaces `enable_backup`, so until that is removed it must be Computed and set ConflictsWith to `enable_backup`
```

## Passing Code

```go
args := map[string]*pluginsdk.Schema{
	"backup_enabled": {
		Type:     pluginsdk.TypeBool,
		Optional: true,
	},
}

if !features.FivePointOh() {
	args["enable_backup"] = &pluginsdk.Schema{
		Type:          pluginsdk.TypeBool,
		Optional:      true,
		Computed:      true,
		ConflictsWith: []string{"backup_enabled"},
		Deprecated:    "`enable_backup` has been deprecated in favour of `backup_enabled` and will be removed in v5.0 of the AzureRM Provider",
	}

	args["backup_enabled"] = &pluginsdk.Schema{
		Type:          pluginsdk.TypeBool,
		Optional:      true,
		Computed:      true,
		ConflictsWith: []string{"enable_backup"},
	}
}
```

## What is checked

A plugin SDK property whose `Deprecated` message names the one property that takes its place, after `in favour of` or `renamed to`.

The old name must be `Computed` and name the new one in its `ConflictsWith`. So must the new name, when its schema is written in the same function. Everything the function says of the new name counts: its first schema, one that replaces it later, and a field set after, such as `args["backup_enabled"].Computed = true`.

`ExactlyOneOf` counts as a conflict. A property in a block is named by the last part of its path.

Not reported: a property replaced by two or more, one deprecated with nothing in its place, and conflicts that are not written out as a list.

## Fix

None is offered. The create, read and update functions have to handle both names too.

## Ignoring Reports

Put `//azignore:AZS032 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Breaking Changes and Deprecations: Breaking Schema Changes and Deprecations](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-breaking-changes.md#breaking-schema-changes-and-deprecations)
- Terraform plugin docs: [Deprecations, Removals, and Renames: Provider Attribute Rename](https://developer.hashicorp.com/terraform/plugin/sdkv2/best-practices/deprecations#provider-attribute-rename)
