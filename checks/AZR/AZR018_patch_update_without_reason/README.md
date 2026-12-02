# AZR018 - an update that sends a PATCH must have a comment saying why

AZR018 reports an update that sends a PATCH with no comment giving the reason.

A PATCH changes only what it is sent. A value the user takes out of the config is never cleared: the apply succeeds, and the next plan shows the same change again. A PUT of the whole resource does not have the problem, so it is the default, and a PATCH has to be argued for.

## Flagged Code

```go
payload := things.UpdatePayload{
	Description: pointer.To(config.Description),
}

if err := client.UpdateThenPoll(ctx, id, payload); err != nil {
	return fmt.Errorf("updating %s: %+v", id, err)
}
```

```text
UpdateThenPoll sends a PATCH, which cannot clear a value taken out of the config - use the PUT, or say why not in a comment: // PATCH is used here because ...
```

## Passing Code

```go
existing, err := client.Get(ctx, id)
// ...
existing.Model.Properties.Description = pointer.To(config.Description)

if err := client.CreateOrUpdateThenPoll(ctx, id, *existing.Model); err != nil {
	return fmt.Errorf("updating %s: %+v", id, err)
}
```

Or, where the API leaves no choice:

```go
// PATCH is used here because the PUT resets the node pools
if err := client.UpdateThenPoll(ctx, id, payload); err != nil {
```

## What is checked

In an update function, typed or not, every call into another package that sends a PATCH. Whether a function does is read from its code, and from the code of what it calls: it names `http.MethodPatch` or `"PATCH"`. Nothing is guessed from the function's name.

A call passes when a comment before it, in the function or above it, has `PATCH` and then `because` in it.

Not reported: a create or a delete; and a call to one of the package's own functions, which is where its reason would be given.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR018 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Best Practices: Updates should default to the PUT method](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/best-practices.md#updates-should-default-to-the-put-method)
