# AZT014 - the resource a test is for must be last in each of its configs

AZT014 reports a test config where the resource or data source the test is for has other resources after it.

Last is where a reader looks for it: after everything it needs, in the same place in every config.

## Flagged Code

```go
func (r StorageQueueResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_queue" "test" {
  name               = "acctestqueue-%d"
  storage_account_id = azurerm_storage_account.test.id
}

resource "azurerm_storage_account" "test" {
  name = "acctest%d"
}
`, r.template(data), data.RandomInteger, data.RandomInteger)
}
```

```text
azurerm_storage_queue.test is what this test is for - put it last in the config, after azurerm_storage_account.test
```

## Passing Code

```go
func (r StorageQueueResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_account" "test" {
  name = "acctest%d"
}

resource "azurerm_storage_queue" "test" {
  name               = "acctestqueue-%d"
  storage_account_id = azurerm_storage_account.test.id
}
`, r.template(data), data.RandomInteger, data.RandomInteger)
}
```

## What is checked

In a test file, what the tests are for is what they hand to `BuildTestData`: `azurerm_storage_queue` and `test`, or `data.azurerm_storage_queue` and `test` for a data source.

Every config written in backticks in that file is read for where its resources and data sources start. When one of them is what a test is for, and the last one is not, it is reported.

Not reported:

- a config with nothing a test is for in it, such as a template
- another of the same kind under another label, such as the `import` copy in a requires-import config
- what comes in through a `%s`, which is not read

A test that needs something made after its resource, such as a child that has to exist to test a setting, takes an ignore with the reason.

## Fix

None is offered. Moving a block can also mean reordering the values handed to `fmt.Sprintf`.

## Ignoring Reports

The report is on the line the config starts on. Put `//azignore:AZT014 - <reason>` on the line above it. The reason is required.

```go
//azignore:AZT014 - <reason>
return fmt.Sprintf(`
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Acceptance Testing: Considerations](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/reference-acceptance-testing.md#considerations)
