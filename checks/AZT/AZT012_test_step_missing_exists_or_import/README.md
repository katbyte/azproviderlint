# AZT012 - each step of a resource's test must check the resource exists and be followed by an import step, and each step of a data source's must check a value and not be

AZT012 reports an acceptance test step that applies a config but does not check what it made or read.

Applying a config proves only that Terraform did not fail.

- **A resource:** the exists check proves it was made, and the import step after it proves what was saved matches what the API gives back. azurerm's testing guide asks for an import step after every step.
- **A data source:** reading values is all it does, so a step that checks none proves nothing. It has nothing to import.

## Flagged Code

```go
func TestAccThing_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")
	r := ThingResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
		},
	})
}
```

```text
step 3 of TestAccThing_update never checks the resource exists - add check.That(data.ResourceName).ExistsInAzure(r) to its Check
step 3 of TestAccThing_update is not followed by an import step - add data.ImportStep() after it
```

A data source's test:

```go
data.DataSourceTest(t, []acceptance.TestStep{
	{
		Config: r.basic(data),
	},
	data.ImportStep(),
})
```

```text
step 1 of TestAccThingDataSource_basic checks no values, and no other step does - check what the data source reads, with check.That(data.ResourceName).Key(...)
step 2 of TestAccThingDataSource_basic is an import step, and a data source has nothing to import - remove it
```

## Passing Code

```go
func TestAccThing_update(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")
	r := ThingResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
		{
			Config: r.complete(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		data.ImportStep(),
	})
}
```

A data source's test:

```go
data.DataSourceTest(t, []acceptance.TestStep{
	{
		Config: r.basic(data),
		Check: acceptance.ComposeTestCheckFunc(
			check.That(data.ResourceName).Key("example_property").HasValue("bar"),
		),
	},
})
```

## What is checked

Steps written out in place where a test is run. A test is a data source's when its data is built for `data.<type>`, and a resource's when it is built for anything else. Where the data is handed in, a test run by one of the `DataSourceTest` functions is a data source's.

A test built for a resource but run by a `DataSourceTest` function could be either, and is left alone.

### A resource's test

Every step of a `TestAcc...` function that hands its steps to `data.ResourceTest` or another of the `Resource...Test` runners. A step is held to this when it sets `Config`, or is made with `data.ApplyStep`.

- the step must check the resource exists: `ExistsInAzure`, or another check whose name has `Exists` in it. `data.ApplyStep` does this itself.
- the next step must import: `data.ImportStep()` or another helper whose name starts with `Import`, or a step with `ImportState: true`. Trying to create the resource again, with `data.RequiresImportErrorStep` or a step expecting `acceptance.RequiresImportError`, also counts.

These are not checked:

- a step that expects an error, only plans, destroys, or checks the resource is gone with `DoesNotExistInAzure`
- a step whose checks only look at a data source reading the resource
- a test with `DataSource` in its name and nothing else to say what it is for, which could be either
- steps built by a function

### A data source's test

At least one step with a `Config` must have a `Check` that looks at a value. A `Check` that is missing, empty, or only asks whether the resource exists in Azure does not. One value in one step is enough: a step before it may only set things up. When no step looks at one, the last such step is reported.

An import step is reported: `data.ImportStep()` or another helper whose name starts with `Import`, or a step with `ImportState: true`.

These are not checked:

- a step that expects an error, only plans or destroys
- a `Check` built by a function, or from a list kept in a variable, which is taken to look at a value
- steps built by a function

## Fix

A data source's import step made by a helper, such as `data.ImportStep()`, is removed. The other reports have no fix.

## Ignoring Reports

Put `//azignore:AZT012 - <reason>` at the end of the step's first line, or on the line above it. The reason is required.

```go
{ //azignore:AZT012 - <reason>
	Config: r.template(data),
},
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Acceptance Testing: Import Step](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#import-step)
- azurerm contributor guide: [Acceptance Testing: Example - Data Source - Basic](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#example---data-source---basic)
- Terraform plugin docs: [Testing Patterns: Import mode](https://developer.hashicorp.com/terraform/plugin/sdkv2/best-practices/testing#import-mode-verify-that-import-and-create-produce-the-same-state)
- Terraform plugin docs: [Testing Patterns: Basic test](https://developer.hashicorp.com/terraform/plugin/sdkv2/best-practices/testing#basic-test-to-verify-attributes)
