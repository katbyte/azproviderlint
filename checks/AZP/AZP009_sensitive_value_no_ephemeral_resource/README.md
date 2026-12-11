# AZP009 - a resource with sensitive values Azure fills in must have an ephemeral resource to read them

AZP009 reports a resource or data source with a sensitive value Azure fills in, such as an account's keys, when no ephemeral resource is named for it.

Terraform keeps every value a resource reads back in state, where anyone who can read the state can read it. An ephemeral resource reads the value when it is needed and never keeps it.

## Flagged Code

```go
func (r Registration) SupportedResources() map[string]*pluginsdk.Resource {
	return map[string]*pluginsdk.Resource{
		"azurerm_thing": resourceThing(),
	}
}

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"primary_key": {
				Type:      pluginsdk.TypeString,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}
```

```text
"azurerm_thing" keeps sensitive values Azure fills in, such as "primary_key", in state - add an ephemeral resource named for it to read them
```

## Passing Code

```go
func (r Registration) EphemeralResources() []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		thing.NewThingKeysEphemeralResource,
	}
}

func (r *ThingKeysEphemeralResource) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_thing_keys"
}
```

## What is checked

A value is one Azure fills in when it is `Computed` and `Sensitive`, those the user can also set included. A deprecated one is left alone.

An ephemeral resource is the resource's when its name is the resource's, or starts with it: `azurerm_thing` or `azurerm_thing_keys` for `azurerm_thing`.

The report is where the resource or data source is registered, as that is where the provider's ephemeral resources are known. These are read:

- a plugin SDK resource, from the function named in `SupportedResources()` or `SupportedDataSources()`, in this package or another
- a typed resource or data source, from its `Arguments()`, `Attributes()` or `Schema()`, in this package or another
- ephemeral resources in this package or one it imports, by the name their `Metadata` gives

When an ephemeral resource's name cannot be read, it could be any resource's, so nothing in that package is reported. A value whose schema comes from a function is not checked.

## No fix

The ephemeral resource has to be written by hand.

## Ignoring Reports

Put `//azignore:AZP009 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

```go
"azurerm_thing": resourceThing(), //azignore:AZP009 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
