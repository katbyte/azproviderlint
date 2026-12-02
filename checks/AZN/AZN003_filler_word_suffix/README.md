# AZN003 - property names must not end in a filler word such as `_properties`

AZN003 reports a property whose name ends in a word that adds nothing.

`firewall_properties` says no more than `firewall`, and the longer name is what every config then has to write.

## Flagged Code

```go
"firewall_properties": {
	Type:     pluginsdk.TypeList,
	Optional: true,
	Elem:     &pluginsdk.Resource{ /* ... */ },
},
```

```text
"firewall_properties" ends in a word that adds nothing - name it "firewall"
```

## Passing Code

```go
"firewall": {
	Type:     pluginsdk.TypeList,
	Optional: true,
	Elem:     &pluginsdk.Resource{ /* ... */ },
},
```

## What is checked

The name a property is given in a schema, whatever its type and wherever its schema comes from:

- in a map of plugin SDK properties, at any depth
- where a property is added to such a map later
- in a map of framework attributes or blocks

A name is reported when its last word is `properties`. The word on its own, or elsewhere in the name, is not: `properties`, `properties_json`.

Nothing in a package named `migration` or `migrations` is checked.

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Options

| Option | Default | Effect |
|---|---|---|
| `word` | `properties` | last words to report, in place of the default |

`word` takes several values: a list in the golangci settings, or the flag repeated or comma-separated on the command line.

```yaml
          AZN003:
            word: [properties, settings, details, info]
```

```bash
azproviderlint -AZN003 -AZN003.word=properties,settings,details,info ./...
```

Which words add nothing is the provider's call: `ip_configuration` and `network_profile` are real names in many APIs, so only `properties` is reported until more are set.

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN003 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: General Property Naming Conventions](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#general-property-naming-conventions)
