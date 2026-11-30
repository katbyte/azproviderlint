# AZP009 - provider code must not import internal/clients, directly or through another package

AZP009 reports an import that pulls `internal/clients` into a service, the sdk or preflight.

`internal/clients` holds every service's client, so a package that imports it depends on the whole provider: it is slow to build and a change anywhere rebuilds it. A resource gets what it needs from its own service's client package instead. One import far down is enough to undo that, which a search for the import line does not find.

## Flagged Code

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

An import in a package under `internal/services`, `internal/sdk` or `internal/preflight` of `internal/clients` itself, or of a package outside those folders that imports it, however many packages lie between.

Not reported:

- a package under `internal/clients`, such as `internal/clients/account`
- test files and `_test` packages, which may import it, and whose imports say nothing about the package they test
- an import of another checked package that gets there: that package is reported where it goes wrong, so one cause gives one report

## No fix

AZP009 only reports. Take what the code needs from the service's own client package, or move the code that needs `internal/clients` out to where it is allowed.

## Options

| Option | Default | Effect |
|---|---|---|
| `package` | azurerm's `internal/clients` | the import path of a package that must not be imported; a list, which replaces the default |
| `within` | azurerm's `internal/services`, `internal/sdk` and `internal/preflight` | the import path of a folder whose packages are checked; a list, which replaces the default |

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        settings:
          AZP009:
            package: [github.com/hashicorp/terraform-provider-azuread/internal/clients]
            within: [github.com/hashicorp/terraform-provider-azuread/internal/services]
```

Set with `-AZP009.<option>` on the CLI, once for each path, or under the rule name in the golangci settings; see the [root README](../../../README.md#options).

## Ignoring Reports

Put `//azignore:AZP009 - <reason>` at the end of the reported import's line, or on the line above it. The reason is required.

```go
import "github.com/hashicorp/terraform-provider-azurerm/internal/clients" //azignore:AZP009 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
