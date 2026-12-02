# AZR020 - read must set every property into state

AZR020 reports a property that the read of its resource or data source never sets.

A property the read leaves alone keeps whatever state already had. A change made outside Terraform is never seen, and after an import it is empty.

## Flagged Code

```go
func (ThingResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name":        {Type: pluginsdk.TypeString, Required: true, ForceNew: true},
		"description": {Type: pluginsdk.TypeString, Optional: true},
	}
}
```

```go
state := ThingModel{
	Name: id.ThingName,
}

return metadata.Encode(&state)
```

```text
"description" is never set in read - set it into state there, so a change made outside Terraform is seen
```

## Passing Code

```go
state := ThingModel{
	Name:        id.ThingName,
	Description: pointer.From(model.Properties.Description),
}

return metadata.Encode(&state)
```

## What is checked

Each property at the top level of a resource or data source, typed or not, against its read.

The read sets a property when it, or a function of the same package it uses, calls `Set` with the property's name, or gives a value to the field of a typed model tagged for it.

Not reported:

- a `Sensitive` property, which the API does not hand back, and a `WriteOnly` one, which is never saved
- a property inside a block, or one that is not written out in the schema, such as `commonschema.Tags()`
- a read that calls `Set` with a name that cannot be read, since it may set anything

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR020 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Extending a Resource: Read function](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-fields-to-resource.md#read-function)
