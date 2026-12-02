# AZS031 - a property's deprecation message must use the agreed wording

AZS031 reports a deprecated property whose message to the user is not worded as agreed.

Worded one way, every message says which property, what replaces it and which version removes it. It can also be found by a search when that version comes.

## Flagged Code

```go
"sku_name": {
	Type:       pluginsdk.TypeString,
	Optional:   true,
	Deprecated: "this property is deprecated, use `sku` instead",
},
```

```text
deprecation message is not worded as agreed - write "`old` has been deprecated in favour of `new` and will be removed in vX.0 of the AzureRM Provider"
```

## Passing Code

```go
"sku_name": {
	Type:       pluginsdk.TypeString,
	Optional:   true,
	Deprecated: "`sku_name` has been deprecated in favour of `sku` and will be removed in v6.0 of the AzureRM Provider",
},
```

## What is checked

The `Deprecated` of a plugin SDK property and the `DeprecationMessage` of a framework attribute or block, when it is a constant.

The wordings azurerm's guides give all pass:

```text
`old` has been deprecated in favour of `new` and will be removed in v6.0 of the AzureRM Provider
`old` has been deprecated in favour of `one` and `two` and will be removed in v6.0 of the AzureRM Provider
`old` has been deprecated and will be removed in v6.0 of the AzureRM Provider
This property has been renamed to `new` and will be removed in v6.0 of the provider
```

The version is a major one, and more may follow it, such as a reason.

A message that starts by naming a property must name its own, by its name or its full path:

```text
deprecation message names `enable_scaling` but the property is `enable_backup`
```

A resource's own deprecation message is not checked, nor is a message put together when the provider runs.

## Options

| Option | Default | Effect |
|---|---|---|
| `pattern` | | regular expressions; a message must match one of them, in place of the wordings above |

`pattern` takes several values: a list in the golangci settings, or the flag repeated on the command line.

```yaml
          AZS031:
            pattern:
              - '^`[a-z0-9_]+` is deprecated and will be removed in v\d+\.0\.$'
```

```bash
azproviderlint -AZS031 '-AZS031.pattern=^`[a-z0-9_]+` is deprecated and will be removed in v\d+\.0\.$' ./...
```

A pattern matches anywhere in the message unless it is anchored with `^` and `$`. Once one is set the built-in wordings no longer pass, unless a pattern allows them.

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZS031 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Breaking Changes and Deprecations: Breaking Schema Changes and Deprecations](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-breaking-changes.md#breaking-schema-changes-and-deprecations)
