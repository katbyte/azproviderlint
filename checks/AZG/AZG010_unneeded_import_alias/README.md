# AZG010 - drop import aliases that are not needed

AZG010 reports an import alias when the package's own name would work just as well: no other import, package-level declaration, local variable, parameter, or builtin in the file goes by that name. That covers aliases that repeat the package name, and aliases left behind once the clash they worked around has gone.

## Flagged Code

```go
import (
	set "github.com/hashicorp/go-set/v3"
	networkValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
)
```

## Passing Code

```go
import (
	"github.com/hashicorp/go-set/v3"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
)
```

```go
// not reported: both packages are named validate
import (
	computeValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/compute/validate"
	networkValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate"
)
```

## What counts

Not reported:

- the name is taken by another import, a package-level declaration, or a builtin
- the name is declared at package level in the package's own test files, which would break the test build
- the name is declared anywhere in the file, even in another function, so the rename would shadow or be shadowed
- two imports share a package name, even if both are aliased, since dropping either alias only works while the other stays
- the name is the file's own package name, or the package an external test file tests, unless `own-package` is set; Go allows it, but `keyvault.BaseClient` inside package `keyvault` reads as a reference to itself
- the alias is the package's real name and the import path does not show it (`devices "…/iothub"`), when `mismatched` is off
- generated files, unless `generated` is set
- the main package `go test` writes to run a package's tests, which lives in the build cache

## The fix

`-fix` removes the alias and renames every use in the file. With `mismatched` off, where the package's name differs from what its path suggests (`v2021_03_01` from `…/2021-03-01`), the fix writes the package's name in place of the alias instead, as goimports would.

Removing one alias can free a name another alias was avoiding, so a second `-fix` run can find more.

With `generated` set, files with the standard `// Code generated ... DO NOT EDIT.` header are reported, but `-fix` leaves them as they are. An unneeded alias there means the generator or its template needs fixing, not the output.

## Packages named differently from their path

```go
devices "github.com/jackofallops/kermit/sdk/iothub/2022-04-30-preview/iothub"
```

Here `devices` is the package's real name: the folder is `iothub`, but its files say `package devices`. It is reported like any other alias. goimports writes the real name into the import because the path does not show it, so it will put the name back after `-fix` removes it.

The mismatch is the package's to fix. Until it is, keep the name and ignore the report, which records why the name is there:

```go
devices "github.com/jackofallops/kermit/sdk/iothub/2022-04-30-preview/iothub" //azignore:AZG010 - package name does not match its path
```

To leave these alone instead, set `mismatched: false`.

## Options

| Option | Default | Effect |
|---|---|---|
| `ignore` | | regular expressions; an import is skipped when its package name matches any of them |
| `allow` | | aliases that are never reported |
| `allow-pattern` | | regular expressions; an alias is never reported when it matches any of them |
| `generated` | false | also check generated files: those with the standard `// Code generated ... DO NOT EDIT.` header, and the provider's `_gen.go` files |
| `own-package` | false | also report an alias that avoids the name of the file's own package |
| `mismatched` | true | report an alias that is the package's real name where the import path does not show it; see [above](#packages-named-differently-from-their-path) |

`ignore`, `allow` and `allow-pattern` take several values: a list in the golangci settings, or the flag repeated on the command line.

```yaml
          AZG010:
            ignore:
              - '^v\d{4}_\d{2}_\d{2}' # versioned SDK packages: v2021_03_01, v2021_04_01_preview
              - '^v\d+_\d+$'          # v7_4
            allow: [log, azValidate]
            allow-pattern: ['Beta$'] # groupBeta, ownerBeta: aliases that show a beta API is in use
```

```bash
azproviderlint -AZG010 '-AZG010.ignore=^v\d{4}_\d{2}_\d{2}' '-AZG010.ignore=^v\d+_\d+$' -AZG010.allow=log -AZG010.allow=azValidate ./...
```

`ignore` is matched against the package's name, not the alias or the import path. A pattern matches anywhere in the name unless it is anchored with `^` and `$`. Give each pattern its own entry; they are not split on commas, since a pattern can contain one (`\d{2,4}`).

`allow` entries are whole alias names. They can also be comma-separated in one entry (`log,azValidate`).

`allow-pattern` is matched against the alias, the same way `ignore` is matched against the package's name.

Under golangci-lint, reports in generated files are also subject to its own `linters.exclusions.generated` setting, which hides them by default.

See the [root README](../../../README.md#options) for where the settings go.

## Ignoring Reports

Put `//azignore:AZG010 - <reason>` at the end of the import line, or on the line above it. The reason is required.

```go
networkValidate "github.com/hashicorp/terraform-provider-azurerm/internal/services/network/validate" //azignore:AZG010 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- Go: [Go Code Review Comments: Imports](https://go.dev/wiki/CodeReviewComments#imports)
