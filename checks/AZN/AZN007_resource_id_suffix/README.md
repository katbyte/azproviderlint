# AZN007 - a property validated as a resource ID must end in `_id`

AZN007 reports a property that is checked as a resource ID and whose name does not end in `_id`.

The name is where a config's author finds out to hand over an ID and not a name. `subnet` could be either; `subnet_id` is not.

## Flagged Code

```go
"subnet": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: commonids.ValidateSubnetID,
},
```

```text
"subnet" is checked as a resource ID - name it "subnet_id"
```

## Passing Code

```go
"subnet_id": {
	Type:         pluginsdk.TypeString,
	Required:     true,
	ValidateFunc: commonids.ValidateSubnetID,
},
```

## What is checked

A plugin SDK property's `ValidateFunc` or a framework attribute's `Validators`, where its schema is written in place. A check is for a resource ID when its name ends in `ID` or `IDOrEmpty` and either starts with `Validate` or is in a package named `validate`: `commonids.ValidateSubnetID`, `azure.ValidateResourceIDOrEmpty`, `validate.VirtualNetworkID`.

A list or set whose values are checked that way must end in `_ids`:

```text
"subnets" holds values checked as resource IDs - name it "subnet_ids"
```

Not reported:

- a check whose name ends in `UUID` or `GUID`
- a property that is not checked as an ID, whatever it holds
- a property whose schema comes from a function
- anything in a package named `migration` or `migrations`

Some names are kept on purpose, such as `scope`. Those take an ignore with the reason.

Renaming a property that has shipped is a breaking change. Until the next major version, ignore the report with a reason.

## Fix

None is offered. The name is also used wherever the property is read and set, in the tests and in the docs.

## Ignoring Reports

Put `//azignore:AZN007 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Property Naming: Resource ID Reference](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-naming.md#resource-id-reference)
