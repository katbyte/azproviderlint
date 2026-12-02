# AZT015 - a data source's test must check values and must not have an import step

AZT015 reports a step of a data source's test that checks no values, and an import step in one.

Reading values is all a data source does, so a step that checks none proves only that the plan did not fail. And a data source has nothing to import.

## Flagged Code

```go
data.DataSourceTest(t, []acceptance.TestStep{
	{
		Config: r.basic(data),
	},
	data.ImportStep(),
})
```

```text
this step of a data source's test checks no values - check what it reads, with check.That(data.ResourceName).Key(...)
a data source has nothing to import - remove the import step
```

## Passing Code

```go
data.DataSourceTest(t, []acceptance.TestStep{
	{
		Config: r.basic(data),
		Check: acceptance.ComposeTestCheckFunc(
			check.That(data.ResourceName).Key("example_property").HasValue("bar"),
			check.That(data.ResourceName).Key("example_optional_bool").HasValue("false"),
		),
	},
})
```

## What is checked

The steps written out where one of the `DataSourceTest` functions is called.

A step with a `Config` must have a `Check` that looks at a value. A `Check` that is missing, empty, or only asks whether the resource exists in Azure is reported. One value is enough; how many properties are checked is not counted.

`data.ImportStep()` is reported, and so is a step with `ImportState: true`.

Not reported:

- a step that expects an error, or only plans
- a `Check` built by a function, which is taken to look at a value
- steps that are built somewhere else and handed over
- a resource's test

## Fix

`data.ImportStep()` is removed. The other reports have no fix.

## Ignoring Reports

Put `//azignore:AZT015 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Acceptance Testing: Example - Data Source - Basic](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#example---data-source---basic)
- Terraform plugin docs: [Testing Patterns: Basic test](https://developer.hashicorp.com/terraform/plugin/sdkv2/best-practices/testing#basic-test-to-verify-attributes)
