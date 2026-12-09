# AZT006 - update tests must apply two different configs

AZT006 reports a test named for an update step that applies a single config, the same config more than once, or configs that say the same thing under different names.

An update test exists to run the resource's Update path. With one config it only proves the resource can be created, and with the same config twice the second apply is a no-op plan. Either way the step the test is named for never runs, and the name says it did.

## Flagged Code

```go
func TestAccThing_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")
	r := ThingResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.complete(data),
		},
		data.ImportStep(),
	})
}
```

## Passing Code

```go
func TestAccThing_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")
	r := ThingResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
		},
		data.ImportStep(),
	})
}
```

## What counts

A test is an update test when a segment of its name after the first underscore starts with `update`: `TestAccThing_update`, `TestAccThing_updateSku`, `testAccThing_list_update`. `TestAccThing_autoUpdateEnabled` is a feature name, not the step, and is left alone. Lowercase `testAcc` helpers count, since sequential tests keep their steps there.

The configs are the `Config` values of the `TestStep` literals in the function body. The same helper with different arguments is a different config.

Two helpers with different names are the same config when they hold the same Terraform, filled with the same values, and are called on and with the same things. That is only looked at where a helper is in the same package, holds one string of Terraform, and has no `if`, `switch` or loop picking what to return. Anything else is compared as written.

Not reported:

- a test with no config steps of its own, which delegates to a helper; the helper is checked instead
- files other than `_test.go`

## No fix

AZT006 only reports. Add a second step with a changed config, or rename the test if it was never meant to update.

## Ignoring Reports

Put `//azignore:AZT006 - <reason>` at the end of the line, or on the line above it. The reason is required.

```go
func TestAccThing_update(t *testing.T) { //azignore:AZT006 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Acceptance Testing: Example - Resource - Update](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#example---resource---update)
- Terraform plugin docs: [Testing Patterns: Update test](https://developer.hashicorp.com/terraform/plugin/sdkv2/best-practices/testing#update-test-verify-configuration-changes)
