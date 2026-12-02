# AZS034 - a property must not accept None, Off or Default as a value

AZS034 reports a property whose validation accepts a value that only means nothing is set, such as `None`.

Terraform already has a way to say that: leave the property out. Accepting the value as well gives two ways to say one thing, and fills configs with lines that say nothing.

## Flagged Code

```go
"shutdown_on_idle": {
	Type:     pluginsdk.TypeString,
	Optional: true,
	ValidateFunc: validation.StringInSlice([]string{
		string(labplan.ShutdownOnIdleModeNone),
		string(labplan.ShutdownOnIdleModeUserAbsence),
		string(labplan.ShutdownOnIdleModeLowUsage),
	}, false),
},
```

```text
"shutdown_on_idle" accepts "None" - leave the property out to mean it
```

## Passing Code

```go
"shutdown_on_idle": {
	Type:     pluginsdk.TypeString,
	Optional: true,
	ValidateFunc: validation.StringInSlice([]string{
		string(labplan.ShutdownOnIdleModeUserAbsence),
		string(labplan.ShutdownOnIdleModeLowUsage),
	}, false),
},
```

Create and update then send `None` when the property is left out, and read leaves it out of state when the API returns `None`.

## What is checked

The values written out in a plugin SDK property's `ValidateFunc` or a framework attribute's `Validators`: in a list, or handed straight to a function. A constant from an SDK is read for what it holds.

`None`, `Off` and `Default` are reported, whatever their case. A longer value that only contains one, such as `Offline`, is not.

Not reported: a check that turns values away, such as `StringNotInSlice`; values that come from a function, such as `PossibleValuesFor...`; a `Default`; and anything in a package named `migration` or `migrations`.

Taking a value away from a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Options

| Option | Default | Effect |
|---|---|---|
| `value` | `None`, `Off`, `Default` | values to report, in place of the default three |

`value` takes several values: a list in the golangci settings, or the flag repeated or comma-separated on the command line.

```yaml
          AZS034:
            value: [None, Off, Default, NotSet]
```

```bash
azproviderlint -AZS034 -AZS034.value=None,Off,Default,NotSet ./...
```

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered. Create, read and update have to turn a property left out into the value and back.

## Ignoring Reports

Put `//azignore:AZS034 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Schema Design Considerations: The None value or similar](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/schema-design-considerations.md#the-none-value-or-similar)
