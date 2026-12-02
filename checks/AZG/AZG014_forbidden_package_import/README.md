# AZG014 - a package may only be imported by the packages allowed to, directly or through another package

AZG014 reports an import that pulls a package in where it is not allowed. It checks nothing until a rule is set.

Some packages are costly to depend on. azurerm's `internal/clients` holds every service's client, so a package that imports it depends on the whole provider: it is slow to build and a change anywhere rebuilds it. One import far down is enough, which a search for the import line does not find. Naming who may import it, and no one else, means a new folder is held to it without anyone listing it.

## Flagged Code

With `internal/clients` allowed only for the provider and its test framework:

```go
package storage

import "github.com/hashicorp/terraform-provider-azurerm/internal/clients"
```

```text
this package must not import internal/clients
```

An import of a package that gets there is reported too, with the way it takes:

```go
package helpers

import "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"
```

```text
this package must not reach internal/clients, and this import does: internal/acceptance/testclient -> internal/clients
```

## Passing Code

```go
package storage

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/storage/client"
)
```

## What counts

In any package of the module that is not in `allow`:

- an import of a `package` itself
- an import of a package that gets to it and is allowed to, or belongs to another module, however many packages lie between

Not reported:

- a package under the one named, such as `internal/clients/account`, unless the rule names it with `/...`
- test files and `_test` packages, when the rule sets `tests: false`
- a package for what only its tests import, which never counts against it
- an import of another package of the module that gets there and is not allowed to: that package is reported where it goes wrong, so one cause gives one report

A path is shown from `internal/` on when it has one.

Where tests need the package, set `tests: false`. Shared test code that needs it then goes in a package of its own, named in `allow`: tests may import it, and anything else that imports it is reported.

## No fix

AZG014 only reports. Take what the code needs from a package it may import, or move code only tests use into a package named in `allow`.

## Options

`rule` is a list, and each entry names packages and who may import them. A path is an import path, and one ending in `/...` takes in everything under it.

| Key | Needed | Effect |
|---|---|---|
| `package` | yes | the packages |
| `allow` | no | the packages that may import them |
| `within` | no | the packages held to the rule; the whole module unless given |
| `tests` | no | false leaves the imports of test files and `_test` packages alone |

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        settings:
          AZG014:
            rule:
              - package: [github.com/hashicorp/terraform-provider-azurerm/internal/clients]
                allow:
                  - github.com/hashicorp/terraform-provider-azurerm
                  - github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/...
                  - github.com/hashicorp/terraform-provider-azurerm/internal/provider/...
                  - github.com/hashicorp/terraform-provider-azurerm/internal/tools/...
                  - github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/testhelpers
                tests: false
```

On the CLI each rule is JSON, and `-AZG014.rule` is repeated for each:

```bash
azproviderlint -AZG014 -AZG014.rule='{"package": ["example.com/mod/clients"], "allow": ["example.com/mod/provider/..."]}' ./...
```

## Ignoring Reports

Put `//azignore:AZG014 - <reason>` at the end of the reported import's line, or on the line above it. The reason is required.

```go
import "github.com/hashicorp/terraform-provider-azurerm/internal/clients" //azignore:AZG014 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Best Practices: Client & Package Dependencies](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/best-practices.md#client--package-dependencies)
