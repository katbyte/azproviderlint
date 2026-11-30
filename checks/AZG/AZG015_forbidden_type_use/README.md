# AZG015 - a type may only be used by the packages allowed to

AZG015 reports a use of a type by a package that is not allowed to use it. It checks nothing until a rule is set.

Some types are kept for a few packages. azurerm's `clients.Client` holds every service's client, and a resource is meant to ask for the one client it needs. [AZG014](../AZG014_forbidden_package_import) says who may import the package; this says who may use the type, which code can do without importing its package.

## Flagged Code

With `clients.Client` allowed only for the provider and its test framework:

```go
func resourceRead(d *pluginsdk.ResourceData, meta interface{}) error {
	client := meta.(*clients.Client).Compute.DisksClient
```

```text
clients.Client must not be used here: use the client's From(meta)
```

A field or method of a value of the type is a use, though the type is never named:

```go
client, _ := testclient.Build()
subscriptionId := client.Account.SubscriptionId
```

## Passing Code

```go
func resourceRead(d *pluginsdk.ResourceData, meta interface{}) error {
	client := computeClient.From(meta).DisksClient
```

## What counts

A use of the type is either of:

- its name, wherever a type is written: a parameter, a result, a variable, a field, a type assertion, a conversion or a literal
- a field or a method of a value of the type, or of a pointer to one

One expression gets one report, so `meta.(*clients.Client).Compute` is reported once.

Not reported:

- the package that declares the type, and the packages in `allow`
- test files and `_test` packages, when the rule sets `tests: false`
- a value of the type handed on untouched, such as `take(testclient.Build())`
- a field or method reached through a struct the type is embedded in

## No fix

AZG015 only reports. What to use in place of the type depends on the code, and the rule's `instead` says what that is.

## Options

`rule` is a list, and each entry names types and who may use them:

| Key | Needed | Effect |
|---|---|---|
| `type` | yes | the types, each written as its package's import path, a dot and its name |
| `allow` | no | import paths of the packages that may use them; one ending in `/...` takes in everything under it |
| `instead` | no | what to use in their place, added to the report |
| `tests` | no | false leaves test files and `_test` packages alone |

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        settings:
          AZG015:
            rule:
              - type: [github.com/hashicorp/terraform-provider-azurerm/internal/clients.Client]
                allow:
                  - github.com/hashicorp/terraform-provider-azurerm/internal/clients/...
                  - github.com/hashicorp/terraform-provider-azurerm/internal/provider/...
                  - github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/...
                instead: use the client's From(meta)
                tests: false
```

On the CLI each rule is JSON, and `-AZG015.rule` is repeated for each:

```bash
azproviderlint -AZG015 -AZG015.rule='{"type": ["example.com/mod/clients.Client"], "allow": ["example.com/mod/provider/..."]}' ./...
```

## Ignoring Reports

Put `//azignore:AZG015 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

```go
client := meta.(*clients.Client) //azignore:AZG015 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
