# AZN006 - a property validated as base64 must end in `_base64`

AZN006 reports a property that is checked as base64 and whose name does not end in `_base64`.

The name is where a config's author finds out the value has to be encoded. Without it they find out from a failed plan.

## Flagged Code

```go
"certificate": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: validation.StringIsBase64,
},
```

```text
"certificate" is checked as base64 - name it "certificate_base64"
```

## Passing Code

```go
"certificate_base64": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: validation.StringIsBase64,
},
```

## What is checked

A plugin SDK property's `ValidateFunc` or a framework attribute's `Validators`, where its schema is written in place. A property is checked as base64 when a function with `Base64` in its name is used there, on its own or among other checks: `validation.StringIsBase64`, a provider's own `Base64EncodedString`.

Its name must end in `_base64`. The suggested name only adds the ending, so `base64_value` is told `base64_value_base64`; `value_base64` is what is meant.

Not reported:

- a property that is not checked as base64, whatever it holds
- a property whose schema comes from a function
- anything in a package named `migration` or `migrations`

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN006 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: General Property Naming Conventions](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#general-property-naming-conventions)
