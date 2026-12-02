# AZN002 - a percentage must end in `_percentage`

AZN002 reports a number property that is a percentage and whose name does not end in `_percentage`.

Named one way, a percentage is told at a glance from a count or a fraction.

## Flagged Code

```go
"sampling_percent": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

```text
"sampling_percent" is a percentage - name it "sampling_percentage"
```

## Passing Code

```go
"sampling_percentage": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

## What is checked

The name of a plugin SDK property of `TypeInt` or `TypeFloat`, or a framework number attribute, that has `percent`, `percentage` or `pct` as one of its words.

It must end in `_percentage`, with no `_in_` before it: `threshold_in_percent` and `scale_down_in_percentage` are both reported. A name that has the word elsewhere is told to end in it:

```text
"percentage_complete" is a percentage - name it to end in _percentage
```

Not reported:

- a property named just `percentage`
- a word that only starts the same, such as `percentile`
- a property that is not a number, such as `percent_encoding_enabled`
- a property whose schema comes from a function, as its type cannot be read
- anything in a package named `migration` or `migrations`

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN002 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: General Property Naming Conventions](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#general-property-naming-conventions)
