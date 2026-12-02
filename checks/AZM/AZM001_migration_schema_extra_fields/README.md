# AZM001 - a state migration's schema must keep only what shape old state was

AZM001 reports a field in a state migration's schema that says more than what shape the old state was.

Terraform reads old state with that schema and never checks a config against it. A default, a validation or a `ForceNew` there does nothing, and reads as if it did.

## Flagged Code

```go
func (CapybaraV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
}
```

```text
a state migration's schema does not need ForceNew - remove it
a state migration's schema does not need ValidateFunc - remove it
```

## Passing Code

```go
"name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

## What is checked

Every plugin SDK schema in a package named `migration` or `migrations`, at any depth.

These fields are kept: `Type`, `Required`, `Optional`, `Computed`, `Elem`, `Set` and `ConfigMode`. Any other is reported.

## Fix

The field is removed. An import it was the last use of may be left for you to remove.

## Ignoring Reports

Put `//azignore:AZM001 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [State Migrations: Walkthrough for adding a state migration](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-state-migrations.md#walkthrough-for-adding-a-state-migration)
- Terraform plugin docs: [Resources - State Migration](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/state-migration)
