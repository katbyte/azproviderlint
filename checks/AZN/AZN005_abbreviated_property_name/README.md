# AZN005 - property names must not use an abbreviation from the list you supply

AZN005 reports a property whose name has a word the settings list as an abbreviation.

`rg_name` reads as `resource_group_name` only to someone who already knows. A config is read by people who do not.

It reports nothing until a list is set.

## Flagged Code

With `rg=resource_group` set:

```go
"rg_name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

```text
"rg_name" uses an abbreviation - name it "resource_group_name"
```

## Passing Code

```go
"resource_group_name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

## What is checked

The name a property is given in a schema, whatever its type and wherever its schema comes from: in a map of plugin SDK properties, where one is added to such a map later, and in a map of framework attributes or blocks.

A name is split at its underscores and each word is looked up. A word that only has the letters in it is not reported: with `vm` set, `vmware_enabled` passes.

Nothing in a package named `migration` or `migrations` is checked.

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Options

| Option | Default | Effect |
|---|---|---|
| `abbreviation` | | an abbreviation and what it stands for, as `short=full` |

`abbreviation` takes several values: a list in the golangci settings, or the flag repeated or comma-separated on the command line. The abbreviation is one word, with no underscore.

```yaml
          AZN005:
            abbreviation:
              - rg=resource_group
              - vm=virtual_machine
              - vnet=virtual_network
```

```bash
azproviderlint -AZN005 -AZN005.abbreviation=rg=resource_group,vm=virtual_machine,vnet=virtual_network ./...
```

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN005 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: General Property Naming Conventions](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#general-property-naming-conventions)
