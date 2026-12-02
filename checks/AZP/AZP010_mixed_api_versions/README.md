# AZP010 - a package must use one version of each API

AZP010 reports a package that imports the same API at more than one version.

Two versions of one API behave differently from one resource to the next, and their types need aliases to tell apart. A feature that needs a newer version should come after the whole service has moved to it.

## Flagged Code

```go
import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2023-09-01/networkinterfaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/bastionhosts"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworks"
)
```

```text
network is used at API version 2023-09-01 here and 2025-07-01 elsewhere in this package - use one version
```

## Passing Code

```go
import (
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/bastionhosts"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/networkinterfaces"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworks"
)
```

## What is checked

Every import, in every file of a package, whose path has a date in it: `2025-07-01`, `2024-01-01-preview`. What comes before the date is the API, and the date is its version.

When a package imports one API at two or more versions, every import is reported that is not at the version most of them use. A tie goes to the newest.

Each package is checked on its own. Two packages of one service that each use a different version are not reported; the package that builds the service's clients imports them all, so that is where a mix shows.

## Fix

None is offered. Moving to another API version changes the types and often the behaviour, and needs the tests run.

## Ignoring Reports

Put `//azignore:AZP010 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [ARM API Versions: Avoid mixing API versions within the same service](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/guide-api-version.md#avoid-mixing-api-versions-within-the-same-service)
