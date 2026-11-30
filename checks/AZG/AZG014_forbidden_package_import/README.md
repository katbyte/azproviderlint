# AZG014 - a package must not import one that is forbidden, directly or through another package

AZG014 reports an import that pulls in a forbidden package. It checks nothing until a rule is set.

Some packages are costly to depend on. azurerm's `internal/clients` holds every service's client, so a package that imports it depends on the whole provider: it is slow to build and a change anywhere rebuilds it. One import far down is enough, which a search for the import line does not find.

## Flagged Code

With `internal/clients` forbidden within `internal/services`:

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

With `test-only: [testhelpers]`, shared test code imported by code that is not a test is reported as well:

```go
package helpers

import "github.com/hashicorp/terraform-provider-azurerm/internal/services/containers/testhelpers"
```

```text
internal/services/containers/testhelpers is for tests only, and this is not a test file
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

In a package under a `within` folder:

- an import of a `package` itself, or of a package outside the `within` folders that imports it, however many packages lie between
- an import of a package named in `test-only`, whether or not it gets to a forbidden package

Not reported:

- a package under a forbidden one, such as `internal/clients/account`
- anything a package named in `test-only` imports
- test files and `_test` packages, unless the rule sets `tests`; what a test imports never counts against the package it tests
- an import of another checked package that gets there: that package is reported where it goes wrong, so one cause gives one report

A path is shown from `internal/` on when it has one.

## No fix

AZG014 only reports. Take what the code needs from a package it may import, or move code only tests use into a package named in `test-only`.

## Options

`rule` is a list, and each entry draws one line between packages:

| Key | Needed | Effect |
|---|---|---|
| `within` | yes | import paths of the folders whose packages are checked |
| `package` | yes | import paths of the packages they must not import |
| `test-only` | no | names of packages only tests may import, such as `testhelpers`, matched on the last part of the path; such a package may import anything |
| `tests` | no | true also checks the imports of test files and `_test` packages |

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        settings:
          AZG014:
            rule:
              - within:
                  - github.com/hashicorp/terraform-provider-azurerm/internal/services
                  - github.com/hashicorp/terraform-provider-azurerm/internal/sdk
                  - github.com/hashicorp/terraform-provider-azurerm/internal/preflight
                package: [github.com/hashicorp/terraform-provider-azurerm/internal/clients]
                test-only: [testhelpers]
```

On the CLI each rule is JSON, and `-AZG014.rule` is repeated for each:

```bash
azproviderlint -AZG014 -AZG014.rule='{"within": ["example.com/mod/services"], "package": ["example.com/mod/clients"]}' ./...
```

## Ignoring Reports

Put `//azignore:AZG014 - <reason>` at the end of the reported import's line, or on the line above it. The reason is required.

```go
import "github.com/hashicorp/terraform-provider-azurerm/internal/clients" //azignore:AZG014 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
