// Package AZP009 defines an analyzer that reports provider code importing a package it must not, directly or through another package.
package AZP009

import (
	"errors"
	"flag"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer checks that the provider's services, sdk and preflight code never pull in internal/clients, which holds every service's client. One
// import of it, however far down, makes a package depend on the whole provider.
var Analyzer = &analysis.Analyzer{
	Name:      "AZP009",
	Doc:       "check that provider code does not import internal/clients, directly or through another package",
	URL:       "https://github.com/katbyte/azproviderlint/blob/main/checks/AZP/AZP009_forbidden_package_import/README.md",
	Run:       run,
	FactTypes: []analysis.Fact{(*reaches)(nil)},
}

const provider = "github.com/hashicorp/terraform-provider-azurerm/internal/"

// banned is each package that must not be reached, and within each folder whose packages must not reach one. Both hold import paths.
var banned, within = []string{provider + "clients"}, []string{provider + "services", provider + "sdk", provider + "preflight"}

func init() {
	Analyzer.Flags.Init("AZP009", flag.ContinueOnError)

	// the first path given for a list replaces its default, and the rest add to it
	given := map[*[]string]bool{}
	list := func(into *[]string) func(string) error {
		return func(path string) error {
			if path == "" || strings.HasSuffix(path, "/") {
				return errors.New("an import path is needed, with no slash on the end")
			}

			if !given[into] {
				*into, given[into] = nil, true
			}
			*into = append(*into, path)

			return nil
		}
	}

	Analyzer.Flags.Func("package", "the import path of a package that must not be imported; repeat for each, which replaces the default", list(&banned))
	Analyzer.Flags.Func("within", "the import path of a folder whose packages are checked; repeat for each, which replaces the default", list(&within))
}

// reaches is what a package's own code, its tests aside, pulls in that it must not: for each banned package it gets to, the packages on the way
// there, ending with the banned one. It is how an import of a package that looks harmless is known not to be.
type reaches struct{ Ways map[string][]string }

func (*reaches) AFact() {}

func (r *reaches) String() string {
	return "reaches " + strings.Join(slices.Sorted(maps.Keys(r.Ways)), ", ")
}

func run(pass *analysis.Pass) (any, error) {
	under := func(path string) bool {
		return slices.ContainsFunc(within, func(dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") })
	}
	checked := under(pass.Pkg.Path())

	// a package's path as it reads inside the provider, from internal on
	short := func(path string) string {
		if _, rest, ok := strings.Cut(path, "/internal/"); ok {
			return "internal/" + rest
		}

		return path
	}

	ways := map[string][]string{}
	for _, file := range pass.Files {
		// a test may import what it likes, and what it imports must not mark the package it tests: nothing that imports the package gets its tests
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		for _, spec := range file.Imports {
			name := pass.TypesInfo.PkgNameOf(spec)
			if name == nil {
				continue
			}

			imported := name.Imported().Path()
			found := map[string][]string{}

			var fact reaches
			if slices.Contains(banned, imported) {
				found[imported] = []string{imported}
			} else if pass.ImportPackageFact(name.Imported(), &fact) {
				for target, way := range fact.Ways {
					found[target] = append([]string{imported}, way...)
				}
			}

			for _, target := range slices.Sorted(maps.Keys(found)) {
				way := found[target]
				if known, ok := ways[target]; !ok || len(way) < len(known) {
					ways[target] = way
				}

				// a checked package that gets there is reported where it does, so importing one is not reported again: one report per cause
				if !checked || (len(way) > 1 && under(imported)) {
					continue
				}

				if len(way) == 1 {
					pass.Reportf(spec.Path.Pos(), "this package must not import %s", short(target))

					continue
				}

				steps := make([]string, len(way))
				for i, step := range way {
					steps[i] = short(step)
				}

				pass.Reportf(spec.Path.Pos(), "this package must not reach %s, and this import does: %s", short(target), strings.Join(steps, " -> "))
			}
		}
	}

	// nothing imports a main package, the one built to run a package's tests among them
	if len(ways) > 0 && pass.Pkg.Name() != "main" {
		pass.ExportPackageFact(&reaches{Ways: ways})
	}

	return nil, nil
}
