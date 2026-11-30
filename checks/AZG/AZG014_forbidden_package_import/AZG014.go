// Package AZG014 defines an analyzer that reports a package importing one it is not allowed to, directly or through another package.
package AZG014

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"maps"
	"path"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/pkgpath"
)

// Analyzer checks that a package the settings name is imported only by the packages they allow, such as the one holding every service's client,
// which a provider wants kept out of its services. One import of it, however far down, is enough, which a search for the import does not find.
var Analyzer = &analysis.Analyzer{
	Name:      "AZG014",
	Doc:       "check that a package is only imported by the packages allowed to, directly or through another package",
	URL:       "https://github.com/katbyte/azproviderlint/blob/main/checks/AZG/AZG014_forbidden_package_import/README.md",
	Run:       run,
	FactTypes: []analysis.Fact{(*reaches)(nil)},
}

// line is one thing the settings ask for: only the packages in Allow may get to a Package. Within is the packages held to that, which is the
// module being checked unless it says otherwise. TestOnly names the packages of shared test code, which may get there and which only a test may
// import, and Tests has a test's imports checked too. All but TestOnly hold import paths, where one ending in /... takes in everything under it.
type line struct {
	Within   []string `json:"within"`
	Package  []string `json:"package"`
	Allow    []string `json:"allow"`
	TestOnly []string `json:"test-only"`
	Tests    bool     `json:"tests"`
}

// lines is every line the settings draw. With none, nothing is checked.
var lines []line

func init() {
	Analyzer.Flags.Init("AZG014", flag.ContinueOnError)
	Analyzer.Flags.Func("rule", `a package and who may import it, as JSON: {"package": [packages], "allow": [packages that may import them], "within": [packages checked, the whole module unless given], "test-only": [names of packages only tests may import], "tests": true to check tests too}; a path ending in /... takes in everything under it; repeat for each`, func(value string) error {
		var l line
		decoder := json.NewDecoder(bytes.NewReader([]byte(value)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&l); err != nil {
			return err
		}

		// a name is the last part of an import path, so has no slash
		bad := func(value string) bool { return value == "" || strings.HasSuffix(value, "/") }
		if len(l.Package) == 0 || slices.ContainsFunc(slices.Concat(l.Within, l.Package, l.Allow, l.TestOnly), bad) || slices.ContainsFunc(l.TestOnly, func(name string) bool { return strings.Contains(name, "/") }) {
			return errors.New("a rule needs package, and it, allow and within are lists of import paths with no slash on the end; test-only takes package names with no slash in them")
		}
		lines = append(lines, l)

		return nil
	})
}

// reaches is what a package's own code, its tests aside, pulls in that some package must not: for each such package it gets to, the packages on
// the way there, ending with that one. It is how an import of a package that looks harmless is known not to be.
type reaches struct{ Ways map[string][]string }

func (*reaches) AFact() {}

func (r *reaches) String() string {
	return "reaches " + strings.Join(slices.Sorted(maps.Keys(r.Ways)), ", ")
}

func run(pass *analysis.Pass) (any, error) {
	if len(lines) == 0 {
		return nil, nil
	}

	// a _test package belongs to the folder of the package it tests
	here := strings.TrimSuffix(pass.Pkg.Path(), "_test")
	// a package the line holds to it: one of this module's, or of those the line names, that is not allowed. A package outside them is never
	// reported, so an import of one that gets there is where the report goes
	checked := func(pkg string, l line) bool {
		within := l.Within
		if len(within) == 0 && pass.Module != nil {
			within = []string{pass.Module.Path + "/..."}
		}

		return (len(within) == 0 || pkgpath.Among(pkg, within)) && !pkgpath.Among(pkg, l.Allow)
	}

	// a package's path as it reads inside its module, from internal on
	short := func(pkg string) string {
		if _, rest, ok := strings.Cut(pkg, "/internal/"); ok {
			return "internal/" + rest
		}

		return pkg
	}

	ways := map[string][]string{}
	for _, file := range pass.Files {
		test := strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go")

		for _, spec := range file.Imports {
			name := pass.TypesInfo.PkgNameOf(spec)
			if name == nil {
				continue
			}

			imported := name.Imported().Path()
			found := map[string][]string{}

			var fact reaches
			if slices.ContainsFunc(lines, func(l line) bool { return pkgpath.Among(imported, l.Package) }) {
				found[imported] = []string{imported}
			} else if pass.ImportPackageFact(name.Imported(), &fact) {
				for target, way := range fact.Ways {
					found[target] = append([]string{imported}, way...)
				}
			}

			// what a test imports must not mark the package it tests, as nothing that imports the package gets its tests
			for target, way := range found {
				if known, ok := ways[target]; !test && (!ok || len(way) < len(known)) {
					ways[target] = way
				}
			}

			// two lines can forbid the same thing, which is said once
			said := map[string]bool{}
			report := func(message string) {
				if !said[message] {
					pass.Reportf(spec.Path.Pos(), "%s", message)
				}
				said[message] = true
			}

			for _, l := range lines {
				// shared test code may import what a test may
				if !checked(here, l) || slices.Contains(l.TestOnly, path.Base(here)) || (test && !l.Tests) {
					continue
				}

				if slices.Contains(l.TestOnly, path.Base(imported)) {
					if !test {
						report(short(imported) + " is for tests only, and this is not a test file")
					}

					continue
				}

				for _, target := range slices.Sorted(maps.Keys(found)) {
					// a checked package that gets there is reported where it does, so importing one is not reported again: one report per cause
					way := found[target]
					if !pkgpath.Among(target, l.Package) || (len(way) > 1 && checked(imported, l)) {
						continue
					}

					if len(way) == 1 {
						report("this package must not import " + short(target))

						continue
					}

					steps := make([]string, len(way))
					for i, step := range way {
						steps[i] = short(step)
					}

					report("this package must not reach " + short(target) + ", and this import does: " + strings.Join(steps, " -> "))
				}
			}
		}
	}

	// nothing imports a main package, the one built to run a package's tests among them
	if len(ways) > 0 && pass.Pkg.Name() != "main" {
		pass.ExportPackageFact(&reaches{Ways: ways})
	}

	return nil, nil
}
