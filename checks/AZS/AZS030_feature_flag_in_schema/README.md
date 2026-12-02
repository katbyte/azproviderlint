# AZS030 - a feature flag must not be used inside a schema

AZS030 reports a schema field or property whose value uses a feature flag.

Flags handled that way end up scattered through the schema. Written once, in one block after the schema, the old behaviour is deleted whole when the flag goes.

## Flagged Code

```go
"version": {
	Type:     pluginsdk.TypeString,
	Optional: true,
	Default: func() any {
		if !features.FivePointOh() {
			return "1"
		}

		return "2"
	}(),
},
```

```text
Default uses features.FivePointOh() inside the schema - write what it will be, and set what it is now in one if block after the schema
```

## Passing Code

```go
args := map[string]*pluginsdk.Schema{
	"version": {
		Type:     pluginsdk.TypeString,
		Optional: true,
		Default:  "2",
	},
}

if !features.FivePointOh() {
	args["version"].Default = "1"
}

return args
```

## What is checked

The value of:

- a field of a plugin SDK schema or a framework attribute, such as `Default` or `ValidateFunc`
- a property in a map of them

It is reported when it calls a version flag, straight (`Computed: !features.FivePointOh()`) or inside a function written and called in place. A version flag is a function in a package named `features` that answers yes or no and whose name ends in `PointOh`. An inline function that uses no flag is not reported.

A flag used after the schema, in the block that sets what it is now, is where it belongs.

Not reported: the `features` package's other functions, such as a setting or `features.DeprecatedInSixPointOh(...)`; and the fields of a resource itself, such as `CustomizeDiff`, which are not its schema.

Nothing in a package named `migration` or `migrations` is checked.

## Fix

None is offered. The schema has to be written as it will be, and the block that sets what it is now placed after it.

## Ignoring Reports

Put `//azignore:AZS030 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Breaking Changes and Deprecations: Breaking Schema Changes and Deprecations](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-breaking-changes.md#breaking-schema-changes-and-deprecations)
