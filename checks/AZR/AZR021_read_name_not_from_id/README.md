# AZR021 - read must take the name and resource group from the ID, not the response

AZR021 reports a read that saves the `name` or `resource_group_name` the API sent back.

The ID holds both as Terraform was given them. The API may hand them back in another case, or leave them out, and saved like that they are a change on every plan.

## Flagged Code

```go
d.Set("name", model.Name)
```

```go
state := ThingModel{
	Name:              pointer.From(model.Name),
	ResourceGroupName: id.ResourceGroupName,
}
```

```text
"name" is taken from the API's response - take it from the ID, which holds it as Terraform was given it
```

## Passing Code

```go
d.Set("name", id.ThingName)
```

```go
state := ThingModel{
	Name:              id.ThingName,
	ResourceGroupName: id.ResourceGroupName,
}
```

## What is checked

In a read function, of a resource or a data source, typed or not, the value given to `name` and `resource_group_name`: with `d.Set`, or to the field of a typed model tagged for it.

A value is from the response when it is a field of something another package declares, with or without `pointer.From` or `*` around it. An ID is told apart by its `ID()` method.

Not reported: a field of one of the package's own types, a value read from the config, a variable, and any other property.

## Fix

None is offered, as the ID's field for the name is different for every resource.

## Ignoring Reports

Put `//azignore:AZR021 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
