# AZR027 - a write-only value must be read with GetWriteOnly

AZR027 reports a write-only value that is read the way an ordinary property is.

Terraform keeps a write-only value out of the plan and state. `d.Get` gives it empty every time and `d.HasChange` never sees it change, so the value the user set is never sent.

## Flagged Code

```go
if d.HasChange("password_wo") {
	payload.Properties.Password = pointer.To(d.Get("password_wo").(string))
}
```

```text
"password_wo" is write-only, so HasChange never sees it change - ask about "password_wo_version"
"password_wo" is write-only, so Get always gives it empty - read it with pluginsdk.GetWriteOnly
```

## Passing Code

```go
if d.HasChange("password_wo_version") {
	woPassword, err := pluginsdk.GetWriteOnly(d, "password_wo", cty.String)
	if err != nil {
		return err
	}

	if !woPassword.IsNull() {
		payload.Properties.Password = pointer.To(woPassword.AsString())
	}
}
```

## What is checked

The write-only properties are the ones the package's schemas write out with `WriteOnly: true`. For each, by name or as the last part of a path:

- `Get`, `GetOk`, `GetOkExists` and `GetChange`
- `HasChange`, `HasChanges` and their `Except` forms
- a field of a typed model tagged for it, which decoding leaves empty

Not checked: a property whose schema a function in another package gives, and state migrations.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZR027 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
