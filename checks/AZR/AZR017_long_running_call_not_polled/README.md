# AZR017 - a long-running SDK call must use its ThenPoll form when it has one

AZR017 reports a call to an SDK operation that has a `ThenPoll` form and is made without it.

The plain call returns once the API has accepted the request. The provider then carries on, and reports success, before the work is done.

## Flagged Code

```go
if _, err := client.CreateOrUpdate(ctx, id, payload); err != nil {
	return fmt.Errorf("creating %s: %+v", id, err)
}
```

```text
CreateOrUpdate returns before the operation is done - use CreateOrUpdateThenPoll, which waits for it
```

## Passing Code

```go
if err := client.CreateOrUpdateThenPoll(ctx, id, payload); err != nil {
	return fmt.Errorf("creating %s: %+v", id, err)
}
```

## What is checked

Every method call outside test files. A call to `X` is reported when what it is called on also has a method named `XThenPoll`, which is how the SDK marks an operation that takes time.

An operation with no `ThenPoll` form is done when it returns, and is not reported.

A call whose response is only polled by hand is reported too.

Not reported: a call whose response is used for more than waiting on it, such as reading a status code or a value from it. The form that waits gives back only an error, so it cannot take that call's place.

Nor is a call followed, in the same function, by a wait on something else: `PollUntilDone` on a poller of the provider's own, or `WaitForState` on a state change. That is written where the SDK's wait will not do.

## Fix

None is offered. The two forms hand back different things, so the code around the call changes with it.

## Ignoring Reports

Put `//azignore:AZR017 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
