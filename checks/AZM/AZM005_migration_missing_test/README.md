# AZM005 - each state migration must have a test, named for the versions it goes between

AZM005 reports a state migration a resource registers that has no test named for it, and a state migration test kept in a file not named for its versions.

A migration runs once on real state and cannot be undone. A test that starts from the older version is the only proof it works.

## Flagged Code

```go
// resource.go
Upgraders: map[int]pluginsdk.StateUpgrade{
	0: migration.CapybaraV0ToV1{},
},
```

```go
// resource_test.go, with no test of the migration
package capybara_test
```

```text
state migration CapybaraV0ToV1 has no test - add one named for its versions, such as TestAccCapybara_V0ToV1_<provider version>
```

## Passing Code

```go
// resource_v0_to_v1_test.go
func TestAccCapybara_V0ToV1_5420(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_capybara", "test")
	r := CapybaraResource{}

	data.ResourceRegressionTest(t, r, []acceptance.TestStep{
		// a step on the old version, then one on this version
	}, "5.42.0")
}
```

## What is checked

A migration is a literal of a type named for two versions, such as `CapybaraV0ToV1`, registered under a number in the resource's folder. Each needs a test in that folder whose name has the same two versions between underscores, such as `_V0ToV1_`.

A missing test has no line of its own, so it is reported at the top of the folder's first test file.

A test named for two versions must also be in a file that ends in them:

```text
TestAccCapybara_V0ToV1_5420 is in resource_test.go - name the file for the versions it tests, ending _v0_to_v1_test.go
```

A folder with no test files at all is not checked. What the test does is not read.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZM005 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [State Migrations: Testing](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-state-migrations.md#testing)
- Terraform plugin docs: [Resources - State Migration](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/state-migration)
