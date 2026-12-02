# AZM003 - a resource's schema version must be one more than its last state migration

AZM003 reports a resource whose schema version does not follow from the state migrations it registers.

Each migration takes state up one version. A version set too low means the last migration never runs; too high, or with a gap, and state is left at a version nothing upgrades.

## Flagged Code

```go
func (r CapybaraResource) StateUpgraders() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: 1,
		Upgraders: map[int]pluginsdk.StateUpgrade{
			0: migration.CapybaraV0ToV1{},
			1: migration.CapybaraV1ToV2{},
		},
	}
}
```

```text
SchemaVersion is 1 but the last state migration starts from version 1 - make it 2
```

## Passing Code

```go
SchemaVersion: 2,
Upgraders: map[int]pluginsdk.StateUpgrade{
	0: migration.CapybaraV0ToV1{},
	1: migration.CapybaraV1ToV2{},
},
```

## What is checked

Wherever a `SchemaVersion` is written next to its migrations, as `StateUpgraders` on a plugin SDK resource or `Upgraders` on a typed one:

- the version is one more than the highest version a migration starts from
- no version between the first and the last migration is missing
- a migration whose type is named for its versions, such as `CapybaraV1ToV2`, is registered under the version it starts from

```text
there is no state migration from version 1, so state at that version is never upgraded
CapybaraV1ToV2 is registered as the state migration from version 0 - register it under 1
```

A plugin SDK resource with a version above 0 and no migrations at all is reported too:

```text
SchemaVersion is 1 but the resource has no state migrations - add one from each version before it
```

Not reported: migrations missing before the first one kept, which may have been dropped on purpose; migrations that are not written out as a map; and a resource that still uses `MigrateState`.

## Fix

A wrong `SchemaVersion` is set to one more than the last migration. The other reports have no fix.

## Ignoring Reports

Put `//azignore:AZM003 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [State Migrations: Walkthrough for adding a state migration](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-state-migrations.md#walkthrough-for-adding-a-state-migration)
- Terraform plugin docs: [Resources - State Migration](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/state-migration)
