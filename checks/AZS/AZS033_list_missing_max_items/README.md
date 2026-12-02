# AZS033 - a list or set of plain values must set MaxItems

AZS033 reports a list or set of plain values the user sets that has no `MaxItems`.

With no limit, one value too many gets through the plan and is turned down by the API part way through an apply.

## Flagged Code

```go
"webhook_uris": {
	Type:     pluginsdk.TypeList,
	Required: true,
	MinItems: 1,
	Elem: &pluginsdk.Schema{
		Type:         pluginsdk.TypeString,
		ValidateFunc: validation.IsURLWithHTTPS,
	},
},
```

```text
list "webhook_uris" has no MaxItems - set how many the API accepts
```

## Passing Code

```go
"webhook_uris": {
	Type:     pluginsdk.TypeList,
	Required: true,
	MinItems: 1,
	MaxItems: 20,
	Elem: &pluginsdk.Schema{
		Type:         pluginsdk.TypeString,
		ValidateFunc: validation.IsURLWithHTTPS,
	},
},
```

## What is checked

A plugin SDK property that is `Required` or `Optional`, is a `TypeList` or `TypeSet`, and whose `Elem` is a schema written in place.

Not reported:

- a list or set of blocks, where `Elem` is a resource
- a map
- a property that is only `Computed`
- an `Elem` that comes from a function
- anything in a package named `migration` or `migrations`

Where the API has no limit, ignore the report and say so in the reason.

## Fix

None is offered. The limit is in the API's spec or its docs.

## Ignoring Reports

Put `//azignore:AZS033 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Schema Design Considerations: Array fields with MinItems and MaxItems](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/schema-design-considerations.md#array-fields-with-minitems-and-maxitems)
