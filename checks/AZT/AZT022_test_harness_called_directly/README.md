# AZT022 - tests must run through internal/acceptance

AZT022 reports a test that calls `resource.Test` or `resource.ParallelTest` itself.

The helpers in the provider's `internal/acceptance` package call the harness for a test, and add what every test needs on the way: the provider, the check that nothing is left behind, and anything that looks at each step, such as a check of the Terraform a step applies. A test that calls the harness itself gets none of that, and nothing says so.

## Flagged Code

```go
func TestAccThing_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccThing_basic(),
			},
		},
	})
}
```

## Passing Code

```go
func TestAccThing_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")
	r := ThingResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
		data.ImportStep(),
	})
}
```

## What counts

A call to `Test` or `ParallelTest` of `terraform-plugin-testing/helper/resource`, or of the older `terraform-plugin-sdk/v2/helper/resource`, from a `_test.go` file.

Not reported:

- `resource.UnitTest`, which runs without Azure
- a test with a step that sets `Query`, which is how a list resource is tested: the helpers cannot run one yet
- the `internal/acceptance` package and the packages under it, where the harness is meant to be called

## No fix

AZT022 only reports. Moving a test onto the helpers changes how it is set up.

## Ignoring Reports

Put `//azignore:AZT022 - <reason>` at the end of the line, or on the line above it. The reason is required.

```go
	resource.ParallelTest(t, resource.TestCase{ //azignore:AZT022 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Acceptance Testing](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md)
