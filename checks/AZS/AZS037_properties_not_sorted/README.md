# AZS037 - required, optional and computed properties must each be sorted A-Z

AZS037 reports a property that is out of A-Z order among the others of its kind.

A schema in one order is a schema where a property is found where a reader looks for it. The docs follow the schema, so they read the same way for every resource too.

## Flagged Code

```go
"tier": {
	Type:     pluginsdk.TypeString,
	Required: true,
},

"sku_name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

```text
"sku_name" is out of order - required properties are sorted A-Z, so it goes before "tier"
```

## Passing Code

```go
"sku_name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},

"tier": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

## What is checked

Each map of plugin SDK properties, a block's on its own. The properties of one kind, in the order they are written, must be A-Z:

- required
- optional, which includes optional and computed
- computed only

A property is reported when it sorts ahead of the one of its kind written before it. Properties a function hands back, such as `commonschema.Location()`, are placed by their name like any other.

No order is asked of `name`, `resource_group_name` and `location`, which go first, or of `tags`, which goes last.

Not checked: that the kinds come in that order, properties added to the map after it is written out, framework schemas, and state migrations.

## Options

| Option | Default | Effect |
|---|---|---|
| `first` | | more properties that go first, and so are not sorted |

It takes several values: a list in the golangci settings, or the flag repeated on the command line.

The ID of what a resource belongs to is written with the name, ahead of the sorted properties. The rule cannot tell which property that is, so name it here.

```yaml
          AZS037:
            first: [virtual_network_id, key_vault_id]
```

```bash
azproviderlint -AZS037 -AZS037.first=virtual_network_id -AZS037.first=key_vault_id ./...
```

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered. azurerm asks for reordering to be its own PR, so it does not hide what else changed.

## Ignoring Reports

Put `//azignore:AZS037 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
