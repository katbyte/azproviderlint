# AZN001 - a number property must name its unit with `_in_`

AZN001 reports a number property whose name ends in a unit that is not joined on with `_in_`.

With `_in_`, the amount and its unit read apart, and every property says it the same way.

## Flagged Code

```go
"timeout_seconds": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

```text
"timeout_seconds" names its unit without _in_ - name it "timeout_in_seconds"
```

## Passing Code

```go
"timeout_in_seconds": {
	Type:     pluginsdk.TypeInt,
	Optional: true,
},
```

## What is checked

The name of a plugin SDK property of `TypeInt` or `TypeFloat`, or a framework number attribute, that ends in one of these units:

- time, in the plural: `milliseconds`, `seconds`, `minutes`, `hours`, `days`, `weeks`, `months`, `years`
- size: `bytes`, `kb`, `mb`, `gb`, `tb`, `pb`, `kib`, `mib`, `gib`, `tib`

Time is counted in plural units, so a single one after `_in_` is reported too:

```text
"expiration_time_in_day" names a single unit of time - name it "expiration_time_in_days"
```

Not reported:

- a single unit of time with no `_in_`, which is as likely a point on the clock or calendar: `start_hour`, `week_day`
- an amount per unit or a count of units: `requests_per_second`, `number_of_days`
- text, which carries its own unit: `"12h"`, `"P1D"`
- a property whose schema comes from a function, as its type cannot be read
- anything in a package named `migration` or `migrations`

A number with no unit in its name at all is not reported either; nothing says what its unit is.

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN001 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: General Property Naming Conventions](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#general-property-naming-conventions)
