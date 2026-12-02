# AZS024 - string properties must be validated

AZS024 reports a string property the user sets that has no validation.

Without it a value the API will refuse is only found part way through an apply. With it Terraform says so when the plan is made.

## Flagged Code

```go
"name": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

```text
string property "name" has no validation - add a ValidateFunc that checks what the API accepts
```

```go
"zones": {
	Type:     pluginsdk.TypeList,
	Optional: true,
	Elem: &pluginsdk.Schema{
		Type: pluginsdk.TypeString,
	},
},
```

```text
the strings in "zones" have no validation - add a ValidateFunc that checks what the API accepts
```

```go
"name": schema.StringAttribute{
	Required: true,
},
```

## Passing Code

```go
"name": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: validate.ThingName,
},
```

```go
"zones": {
	Type:     pluginsdk.TypeList,
	Optional: true,
	Elem: &pluginsdk.Schema{
		Type:         pluginsdk.TypeString,
		ValidateFunc: validation.StringInSlice([]string{"1", "2", "3"}, false),
	},
},
```

```go
"name": schema.StringAttribute{
	Required:   true,
	Validators: []validator.String{stringvalidator.LengthBetween(3, 24)},
},
```

## What is checked

- a plugin SDK string that is `Required` or `Optional`: it needs a `ValidateFunc` or `ValidateDiagFunc`
- the strings in a list or set that is `Required` or `Optional`: the `Elem` needs one
- a framework `StringAttribute` that is `Required` or `Optional`: it needs `Validators`

A schema handed back by a function is followed into whichever package the function is in. One in the provider's own code is reported where it is written. One from another module, such as `commonschema.ZoneSingleOptionalComputed()` from go-azure-helpers, is reported where it is used, as the provider cannot change it:

```text
string property "zone" has no validation in commonschema.ZoneSingleOptionalComputed() - add a ValidateFunc that checks what the API accepts
```

The rule only looks for validation being there. Whether it checks enough is for a reviewer, unless `strict` is set.

These are not reported:

- a property that is only `Computed`, which the user does not set
- the strings in a map, which cannot be checked one by one
- a property with `Deprecated` or `DeprecationMessage` set, which is on its way out
- anything in a package named `migration` or `migrations`, which is what old state looked like
- a schema in a test file, which is never shipped

Adding validation to a property that has shipped can refuse a value that used to work. Take care that what is added is no stricter than the API.

## Options

`strict: true` also reports a string whose only validation is that it is not empty: `validation.StringIsNotEmpty`, `StringIsNotWhiteSpace` or `NoZeroValues`, or the framework's `stringvalidator.LengthAtLeast(1)` on its own. It is off by default.

```go
"name": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: validation.StringIsNotEmpty,
},
```

```text
string property "name" is only checked for not being empty - add a ValidateFunc that checks what the API accepts
```

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        settings:
          AZS024:
            strict: true
```

```sh
azproviderlint -AZS024 -AZS024.strict ./...
```

## Fix

None is offered. What a valid value looks like is in the API's spec or its docs.

## Ignoring Reports

Put `//azignore:AZS024 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

```go
"name": { //azignore:AZS024 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Schema Design Considerations: Validation](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/schema-design-considerations.md#validation)
- Terraform plugin docs: [Schema Behaviors: ValidateFunc](https://developer.hashicorp.com/terraform/plugin/sdkv2/schemas/schema-behaviors#validatefunc)
