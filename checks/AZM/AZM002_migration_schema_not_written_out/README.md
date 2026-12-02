# AZM002 - a state migration's schema must be written out, not built from a function or a feature flag

AZM002 reports a state migration's schema that takes a property from a shared function, or that turns on a feature flag.

The schema has to stay what it was when the migration was written. A shared function or a flag changes later, and the migration then reads old state with the wrong schema.

## Flagged Code

```go
func (CapybaraV0ToV1) Schema() map[string]*pluginsdk.Schema {
	out := map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
	}

	if !features.FivePointOh() {
		out["tags"] = commonschema.Tags()
	}

	return out
}
```

```text
a state migration's schema must be written out - copy what commonschema.Location() gave when the migration was written
a state migration's schema must not turn on features.FivePointOh() - write out what the schema was
```

## Passing Code

```go
func (CapybaraV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"location": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"tags": {
			Type:     pluginsdk.TypeMap,
			Optional: true,
			Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
		},
	}
}
```

## What is checked

In a package named `migration` or `migrations`, every function that hands back a plugin SDK property, a map of them, or a block's resource. Inside it:

- a call to a function from another package that hands back any of those
- a call to a function from a package named `features`

A function in the migration's own package is not reported: it is as fixed as the migration is. Nor is anything in the function that upgrades the state.

## Fix

None is offered. Copy what the function gave at the time, which may not be what it gives now.

## Ignoring Reports

Put `//azignore:AZM002 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [State Migrations: Walkthrough for adding a state migration](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-state-migrations.md#walkthrough-for-adding-a-state-migration)
- Terraform plugin docs: [Resources - State Migration](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/state-migration)
