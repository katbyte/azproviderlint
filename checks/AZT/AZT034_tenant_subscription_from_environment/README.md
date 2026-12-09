# AZT034 - tests must not read the tenant or subscription ID from the environment

AZT034 reports a test that reads `ARM_TENANT_ID` or `ARM_SUBSCRIPTION_ID` with `os.Getenv` or `os.LookupEnv`.

Terraform already knows which tenant and subscription it is signed in to. A test that reads them from the environment is tied to one way of setting the tests up, and fails or uses the wrong value where they are signed in another way.

## Flagged Code

```go
func (r ThingResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  tenant_id = "%s"
}
`, data.RandomInteger, os.Getenv("ARM_TENANT_ID"))
}
```

## Passing Code

```go
func (r ThingResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  tenant_id = data.azurerm_client_config.current.tenant_id
}
`, data.RandomInteger)
}
```

Where the Go needs the subscription, `data.Subscriptions.Primary` holds it.

## What is looked at

Calls to `os.Getenv` and `os.LookupEnv` in `_test.go` files, with the name typed out or held in a constant.

Not reported:

- other variables, such as `ARM_SUBSCRIPTION_ID_ALT` and `ARM_TEST_LOCATION`
- `ARM_CLIENT_ID` and `ARM_CLIENT_SECRET`, which are AZT002's
- files that are not tests: the provider and the test helpers have to read these

## No fix

AZT034 only reports. Take the value from `data.azurerm_client_config`, or from the test data.

## Ignoring Reports

Put `//azignore:AZT034 - <reason>` at the end of the line, or on the line above it. The reason is required.

```go
tenantID := os.Getenv("ARM_TENANT_ID") //azignore:AZT034 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
