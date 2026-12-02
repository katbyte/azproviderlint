# AZN004 - SKU details must be one `sku` property or block, not separate `sku_` properties

AZN004 reports a property whose name starts with `sku_`.

The parts of a SKU belong in one place: a `sku` property when there is one part, a `sku` block when there are several. Separate `sku_name`, `sku_family` and `sku_capacity` properties are the older way, and new ones should not add to it.

## Flagged Code

```go
"sku_name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},

"sku_capacity": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

```text
"sku_name" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "name" in it
"sku_capacity" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "capacity" in it
```

## Passing Code

```go
"sku": {
	Type:     pluginsdk.TypeList,
	Required: true,
	MaxItems: 1,
	Elem: &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Type:     pluginsdk.TypeString,
				Required: true,
			},

			"capacity": {
				Type:     pluginsdk.TypeInt,
				Optional: true,
			},
		},
	},
},
```

When the name is all there is, a `sku` property of `TypeString` does.

## What is checked

The name a property is given in a schema, whatever its type and wherever its schema comes from: in a map of plugin SDK properties, where one is added to such a map later, and in a map of framework attributes or blocks.

A name that only has the letters in it is not reported: `premium_sku`, `allowed_skus`. Nor is anything in a package named `migration` or `migrations`.

Changing a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Fix

None is offered. Moving the parts into a block changes how the resource reads and sends them.

## Ignoring Reports

Put `//azignore:AZN004 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Schema Design Considerations: SKU fields](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/schema-design-considerations.md#sku-fields)
