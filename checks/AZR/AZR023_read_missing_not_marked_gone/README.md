# AZR023 - a resource's read must mark a missing resource as gone

AZR023 reports a resource's read that never takes the resource out of state.

When something is deleted outside Terraform, the read is where that is found out. Marked as gone, the next plan creates it again. Returned as an error, every plan fails until someone edits state by hand.

## Flagged Code

```go
resp, err := client.Get(ctx, *id)
if err != nil {
	return fmt.Errorf("retrieving %s: %+v", *id, err)
}
```

```text
this read never marks the resource as gone - when Azure no longer has it, return metadata.MarkAsGone(id)
```

## Passing Code

```go
resp, err := client.Get(ctx, *id)
if err != nil {
	if response.WasNotFound(resp.HttpResponse) {
		return metadata.MarkAsGone(*id)
	}

	return fmt.Errorf("retrieving %s: %+v", *id, err)
}
```

In a resource that is not typed:

```go
if response.WasNotFound(resp.HttpResponse) {
	d.SetId("")
	return nil
}
```

## What is checked

The read of every resource, typed or not. It passes when it, or a function of the same package it uses, calls `MarkAsGone` or `SetId("")`.

Only that the call is there is checked, not that it is reached when the API says not found.

A data source is not checked: one that finds nothing is an error. It is told apart by having no create.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR023 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
