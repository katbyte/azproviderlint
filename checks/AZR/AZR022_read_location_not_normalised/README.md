# AZR022 - a read must normalise the location it saves

AZR022 reports a read that saves the location as the API returned it.

The API hands back `West Europe` for a config's `westeurope`. Saved as returned, that is a change on every plan.

## Flagged Code

```go
d.Set("location", model.Location)
```

```go
state.Location = pointer.From(model.Location)
```

```text
location is saved as the API returned it - normalise it with location.NormalizeNilable
```

## Passing Code

```go
d.Set("location", location.NormalizeNilable(model.Location))
```

```go
state.Location = location.NormalizeNilable(model.Location)
```

## What is checked

In a read function, of a resource or a data source, typed or not, and in the functions of the same package it uses, such as a flatten:

- `d.Set("location", ...)`
- a value given to the field of a typed model tagged `tfschema:"location"`, by assignment or where the model is written out

The value must come straight from a function with `Normalize` in its name.

Not reported: a variable, which holds whatever was put in it earlier; a constant; a property with another name, such as `home_location`; and anything a read does not use.

## Fix

The value is wrapped in `location.Normalize`, or `location.NormalizeNilable` for a pointer. A `pointer.From` around it is taken off. There is no fix when the file does not already import the `location` helpers.

## Ignoring Reports

Put `//azignore:AZR022 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
- go-azure-helpers: [`location.Normalize`](https://pkg.go.dev/github.com/hashicorp/go-azure-helpers/resourcemanager/location#Normalize)
