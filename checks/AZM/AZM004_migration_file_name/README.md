# AZM004 - a state migration's file must be named for the versions it goes between

AZM004 reports a state migration kept in a file that is not named for the two versions it goes between.

Named that way, a resource's migrations sort in order and the one for a version is found by its file name.

## Flagged Code

```go
// migration/capybara.go
type CapybaraV0ToV1 struct{}
```

```text
state migration CapybaraV0ToV1 is in capybara.go - name the file for its versions, ending _v0_to_v1.go
```

## Passing Code

```go
// migration/capybara_v0_to_v1.go
type CapybaraV0ToV1 struct{}
```

## What is checked

In a package named `migration` or `migrations`, every type whose name ends in two versions, such as `V0ToV1` or `V0toV1`. Its file must end in the same two, in lower case: `_v0_to_v1.go`.

So one file holds one migration. A type that is not named for two versions is not reported, as nothing says which versions it is for.

## Fix

None is offered. Rename the file, or move the type to one of its own.

## Ignoring Reports

Put `//azignore:AZM004 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [State Migrations: Conventions within the AzureRM Provider](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-state-migrations.md#conventions-within-the-azurerm-provider)
- Terraform plugin docs: [Resources - State Migration](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/state-migration)
