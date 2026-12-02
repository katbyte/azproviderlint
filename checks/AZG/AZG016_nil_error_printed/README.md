# AZG016 - an error must not be printed where it is nil

AZG016 reports an error put into a message at a place where it can be nil. The user would see `retrieving Thing: <nil>` and learn nothing about what went wrong.

## Flagged Code

One check for two problems. When the request works but comes back empty, `err` is nil:

```go
resp, err := client.Get(ctx, id)
if err != nil || resp.Model == nil {
	return fmt.Errorf("retrieving %s: %+v", id, err)
}
```

An error already returned above, printed under a later check:

```go
if resp.Model == nil {
	return fmt.Errorf("retrieving %s: %+v", id, err)
}
```

One error checked and another printed:

```go
if pollErr != nil {
	return fmt.Errorf("waiting for %s: %+v", id, err)
}
```

## Passing Code

```go
resp, err := client.Get(ctx, id)
if err != nil {
	return fmt.Errorf("retrieving %s: %+v", id, err)
}

if resp.Model == nil {
	return fmt.Errorf("retrieving %s: `model` was nil", id)
}
```

## What counts

An error can be nil once a check has found it nil: after `if err != nil { return ... }`, inside `if err == nil`, or in the body of `if err != nil || ...`. It stops counting when it is given a new value.

It is printed when it is handed, as `err` or `err.Error()`, to a function that takes any number of values of any type: `fmt.Errorf`, `log.Printf`, `t.Fatalf` and the like. `err.Error()` on a nil error crashes, and the report says so.

Not reported:

- an error only printed where a check found it was not nil
- an error printed under an `if` that asks for `err == nil`, as a test does to say `expected an error, got <nil>`
- an error that a function declared inside the same function changes, or whose address is taken
- `return err`, or an error handed to any other kind of function

## The fix

`-fix` rewrites what it can and leaves the rest to be done by hand.

- **`if err != nil || ...`** is split in two. The second half has the same body, with each message ending in what was missing in place of the error: `` `model` was nil ``, `` `model` or `properties` was nil ``, `` `name` was empty ``. It becomes an `else if` when the first half does not always return, or the `if` declares a value or has an `else`.
- **A later check** for nil or empty gets the same new ending.
- **The wrong error** is swapped for the one the `if` checked, when the body does not already use it.

A message with nothing left to format becomes `errors.New`, and the import is added when missing.

No fix is offered when the other check is not for nil or empty (`!ok`, `port < 1`), or when the error is not the last thing in the message.

The second half keeps everything else the body did, such as a not-found check. Read it over: some of it may no longer be needed, and the old message may not read well with its new ending.

## Ignoring Reports

Put `//azignore:AZG016 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [New Resource: Step 4: Scaffold an empty/new Resource](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-new-resource.md#step-4-scaffold-an-emptynew-resource)
