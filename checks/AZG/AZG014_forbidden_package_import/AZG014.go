// Package AZG014 defines an analyzer that reports a package importing one it is not allowed to, directly or through another package.
package AZG014

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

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
// module being checked unless it says otherwise, and Tests is whether a test's imports are checked, which they are unless it says not. Each list holds import paths, where one ending in
// /... takes in everything under it. Tags are build tags: with any, the imports are read as the code would be built with them.
type line struct {
	Within  []string `json:"within"`
	Package []string `json:"package"`
	Allow   []string `json:"allow"`
	Tests   bool     `json:"tests"`
	Tags    []string `json:"tags"`
}

// lines is every line the settings draw. With none, nothing is checked.
var lines []line

func init() {
	Analyzer.Flags.Init("AZG014", flag.ContinueOnError)
	Analyzer.Flags.Func("rule", `a package and who may import it, as JSON: {"package": [packages], "allow": [packages that may import them], "within": [packages checked, the whole module unless given], "tests": false to leave tests alone, "tags": [build tags to read the imports under]}; a path ending in /... takes in everything under it; repeat for each`, func(value string) error {
		l := line{Tests: true}
		decoder := json.NewDecoder(bytes.NewReader([]byte(value)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&l); err != nil {
			return err
		}

		if len(l.Package) == 0 || slices.ContainsFunc(slices.Concat(l.Within, l.Package, l.Allow), func(path string) bool { return path == "" || strings.HasSuffix(path, "/") }) {
			return errors.New("a rule needs package, and it, allow and within are lists of import paths with no slash on the end")
		}
		if slices.ContainsFunc(l.Tags, func(tag string) bool { return tag == "" || strings.ContainsAny(tag, " ,!") }) {
			return errors.New("tags is a list of build tags, each one word")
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

// tagged is what has been read from disk for the lines that set tags, kept for the whole run: for a set of tags and a folder, what the package
// there reaches. A folder is read once however many packages import it.
var tagged struct {
	sync.Mutex

	ways map[string]map[string][]string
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

	// report says what is wrong with one import, given what it gets to, for the lines read under these tags: none, or the tags joined by commas
	report := func(at token.Pos, imported string, test bool, found map[string][]string, tags string) {
		// two lines can forbid the same thing, which is said once
		said := map[string]bool{}
		for _, l := range lines {
			if strings.Join(l.Tags, ",") != tags || !checked(here, l) || (test && !l.Tests) {
				continue
			}

			with := ""
			if tags != "" {
				with = " when built with -tags=" + tags
			}

			for _, target := range slices.Sorted(maps.Keys(found)) {
				// a checked package that gets there is reported where it does, so importing one is not reported again: one report per cause
				way := found[target]
				if !pkgpath.Among(target, l.Package) || (len(way) > 1 && checked(imported, l)) {
					continue
				}

				message := "this package must not import " + short(target) + with
				if len(way) > 1 {
					steps := make([]string, len(way))
					for i, step := range way {
						steps[i] = short(step)
					}

					message = "this package must not reach " + short(target) + with + ", and this import does: " + strings.Join(steps, " -> ")
				}

				if !said[message] {
					pass.Reportf(at, "%s", message)
				}
				said[message] = true
			}
		}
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
			if slices.ContainsFunc(lines, func(l line) bool { return len(l.Tags) == 0 && pkgpath.Among(imported, l.Package) }) {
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

			report(spec.Path.Pos(), imported, test, found, "")
		}
	}

	// nothing imports a main package, the one built to run a package's tests among them
	if len(ways) > 0 && pass.Pkg.Name() != "main" {
		pass.ExportPackageFact(&reaches{Ways: ways})
	}

	// The lines that set tags are read from disk, as what was loaded is the code built without them. Packages are found from where this one is:
	// the module's own under its root, any other under its vendor folder, and with no module, each under the folder this one's path starts from.
	if len(pass.Files) == 0 || !slices.ContainsFunc(lines, func(l line) bool { return len(l.Tags) > 0 }) {
		return nil, nil
	}

	module, inside := "", "/"+here
	if pass.Module != nil {
		module = pass.Module.Path
		inside = strings.TrimPrefix(here, module)
	}

	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	root, isUnder := strings.CutSuffix(filepath.ToSlash(dir), inside)
	if !isUnder {
		return nil, nil
	}

	folder := func(pkg string) string {
		switch {
		case module == "":
			return filepath.Join(root, pkg)
		case pkg == module || strings.HasPrefix(pkg, module+"/"):
			return filepath.Join(root, strings.TrimPrefix(pkg, module))
		}

		return filepath.Join(root, "vendor", pkg)
	}

	tagged.Lock()
	defer tagged.Unlock()

	if tagged.ways == nil {
		tagged.ways = map[string]map[string][]string{}
	}

	for _, tags := range slices.Compact(slices.Sorted(func(yield func(string) bool) {
		for _, l := range lines {
			if len(l.Tags) > 0 && !yield(strings.Join(l.Tags, ",")) {
				return
			}
		}
	})) {
		built := build.Default
		built.BuildTags = strings.Split(tags, ",")

		// what a package gets to, through the files built with the tags, its tests aside; a folder that cannot be read gets nowhere
		var reach, through func(pkg string) map[string][]string
		reach = func(pkg string) map[string][]string {
			key := tags + "\x00" + folder(pkg)
			if found, done := tagged.ways[key]; done {
				return found
			}
			tagged.ways[key] = nil

			in, _ := built.ImportDir(folder(pkg), 0)
			if in == nil {
				return nil
			}

			found := map[string][]string{}
			for _, imported := range in.Imports {
				for target, way := range through(imported) {
					if known, ok := found[target]; !ok || len(way) < len(known) {
						found[target] = way
					}
				}
			}
			tagged.ways[key] = found

			return found
		}

		// what one import gets to: the package itself when a line names it, and otherwise what that package reaches
		through = func(imported string) map[string][]string {
			if slices.ContainsFunc(lines, func(l line) bool { return strings.Join(l.Tags, ",") == tags && pkgpath.Among(imported, l.Package) }) {
				return map[string][]string{imported: {imported}}
			}

			found := map[string][]string{}
			for target, way := range reach(imported) {
				found[target] = append([]string{imported}, way...)
			}

			return found
		}

		each := func(file *ast.File, name string) {
			for _, spec := range file.Imports {
				if imported, err := strconv.Unquote(spec.Path.Value); err == nil {
					report(spec.Path.Pos(), imported, strings.HasSuffix(name, "_test.go"), through(imported), tags)
				}
			}
		}

		// this package's own files built with the tags: the ones loaded that still are, and the ones left out that now are
		for _, file := range pass.Files {
			name := pass.Fset.Position(file.Pos()).Filename

			// only a file that says when it is built can stop being
			constrained := slices.ContainsFunc(file.Comments, func(group *ast.CommentGroup) bool {
				return group.Pos() < file.Package && slices.ContainsFunc(group.List, func(c *ast.Comment) bool { return constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text) })
			})
			if constrained {
				if match, err := built.MatchFile(filepath.Dir(name), filepath.Base(name)); err != nil || !match {
					continue
				}
			}

			each(file, name)
		}

		for _, name := range pass.IgnoredFiles {
			if match, err := built.MatchFile(filepath.Dir(name), filepath.Base(name)); err != nil || !match {
				continue
			}

			// read here, so there are places to report at; a file of another package in the folder is that package's
			file, err := parser.ParseFile(pass.Fset, name, nil, parser.ImportsOnly)
			if err != nil || strings.TrimSuffix(file.Name.Name, "_test") != strings.TrimSuffix(pass.Pkg.Name(), "_test") {
				continue
			}

			each(file, name)
		}
	}

	return nil, nil
}
