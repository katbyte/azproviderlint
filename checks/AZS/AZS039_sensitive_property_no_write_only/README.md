# AZS039 - a sensitive property the user sets must have a write-only property beside it

AZS039 reports a sensitive property the user sets that has no `<name>_wo` property beside it.

Terraform keeps a sensitive value in state, where anyone who can read the state can read it. A write-only value is sent to Azure and never kept.

## Flagged Code

```go
"password": {
	Type:      pluginsdk.TypeString,
	Optional:  true,
	Sensitive: true,
},
```

```text
sensitive property "password" is kept in state - add a write-only "password_wo" beside it
```

## Passing Code

```go
"password": {
	Type:          pluginsdk.TypeString,
	Optional:      true,
	Sensitive:     true,
	ConflictsWith: []string{"password_wo"},
},

"password_wo": {
	Type:          pluginsdk.TypeString,
	Optional:      true,
	WriteOnly:     true,
	RequiredWith:  []string{"password_wo_version"},
	ConflictsWith: []string{"password"},
},

"password_wo_version": {
	Type:         pluginsdk.TypeInt,
	Optional:     true,
	RequiredWith: []string{"password_wo"},
	ValidateFunc: validation.IntAtLeast(1),
},
```

[AZS029](../AZS029_write_only_property_wiring) checks that the write-only property is tied to its version and to the one it stands in for.

## What is checked

Plugin SDK properties and framework resource attributes that are `Sensitive` and `Required` or `Optional`, those that are also `Computed` included.

These are left alone:

- one that is only read back, as there is nothing to send
- a deprecated one, which is on its way out
- a block, which cannot be write-only
- the provider's own settings, which are never kept in state
- data sources, in files named for one, and the framework's schemas other than a resource's, none of which can have a write-only property
- test files and state migrations

A property whose schema comes from a function is not checked.

## No fix

The write-only property needs a version beside it and code to read it, which are better written by hand.

## Ignoring Reports

Put `//azignore:AZS039 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

```go
"password": { //azignore:AZS039 - <reason>
```

To hold new properties to the rule while older ones wait for their write-only property, put this on each of the older ones.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
