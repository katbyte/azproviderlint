# AZR024 - a resource's create must check for an existing resource

AZR024 reports a resource's create that never checks whether the resource is already there.

Azure's create is also its update. Without the check, a create aimed at something that already exists quietly takes it over and overwrites it, where the user should be told to import it.

## Flagged Code

```go
func (r ThingResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id := things.NewThingID(subscriptionId, config.ResourceGroupName, config.Name)

			if err := client.CreateOrUpdateThenPoll(ctx, id, payload); err != nil {
```

```text
this create never checks whether the resource already exists - look it up first, and when it is there return metadata.ResourceRequiresImport(r.ResourceType(), id)
```

## Passing Code

```go
existing, err := client.Get(ctx, id)
if err != nil && !response.WasNotFound(existing.HttpResponse) {
	return fmt.Errorf("checking for the presence of an existing %s: %+v", id, err)
}
if !response.WasNotFound(existing.HttpResponse) {
	return metadata.ResourceRequiresImport(r.ResourceType(), id)
}
```

In a resource that is not typed, the error is `tf.ImportAsExistsError("azurerm_thing", id.ID())`.

## What is checked

The create of every resource, typed or not, including a function that serves as both create and update. It passes when it, or a function it uses, calls `ResourceRequiresImport` or a function whose name starts with `ImportAsExists`. That function can be in another package of the provider, such as a helper several resources share.

Only that the call is there is checked. Whether it sits inside the check of the overwrite feature flag is AZR012's to say.

## Fix

None is offered.

A resource that is one setting of another, with nothing of its own to exist, has no check to make. Ignore the report and say so.

## Ignoring Reports

Put `//azignore:AZR024 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
- azurerm contributor guide: [Acceptance Testing: Example - Resource - Requires Import](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#example---resource---requires-import)
