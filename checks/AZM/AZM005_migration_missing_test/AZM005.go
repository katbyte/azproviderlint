// Package AZM005 defines an analyzer that reports a state migration with no test named for it.
package AZM005

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer checks that each state migration a resource registers has a test named for the versions it goes between, in a file named for them
// too: a migration runs once on real state and cannot be undone, so a test from the older version is the only proof it works.
var Analyzer = &analysis.Analyzer{
	Name: "AZM005",
	Doc:  "check that each state migration has a test, named for the versions it goes between",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZM/AZM005_migration_missing_test/README.md",
	Run:  run,
}

var (
	// migrated are the two versions a state migration's type is named for, as in CapybaraV0ToV1.
	migrated = regexp.MustCompile(`V(\d+)ToV(\d+)$`)

	// tested are the two versions a state migration's test is named for, as in TestAccCapybara_V0ToV1_5420.
	tested = regexp.MustCompile(`_V(\d+)ToV(\d+)(?:_|$)`)
)

func run(pass *analysis.Pass) (any, error) {
	dir := ""
	for _, file := range pass.Files {
		if filename := pass.Fset.Position(file.Pos()).Filename; strings.HasSuffix(filename, "_test.go") {
			dir = filepath.Dir(filename)
		}
	}
	if dir == "" {
		return nil, nil
	}

	// Test files may be a separate package from the one they test, so the folder is read from disk. Syntax is enough: a migration is registered
	// as a literal of its type under the version it starts from, and a test says its versions in its name.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var migrations []string
	hasTest := map[string]bool{}
	first := ""
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}

		parsed, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}

		if strings.HasSuffix(entry.Name(), "_test.go") {
			if first == "" {
				first = entry.Name()
			}

			for _, decl := range parsed.Decls {
				if fn, isFunc := decl.(*ast.FuncDecl); isFunc && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
					if m := tested.FindStringSubmatch(fn.Name.Name); len(m) == 3 {
						hasTest[m[1]+" to "+m[2]] = true
					}
				}
			}

			continue
		}

		ast.Inspect(parsed, func(n ast.Node) bool {
			kv, isPair := n.(*ast.KeyValueExpr)
			if !isPair {
				return true
			}

			value := kv.Value
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			lit, isLit := value.(*ast.CompositeLit)
			if version, isVersion := kv.Key.(*ast.BasicLit); !isLit || !isVersion || version.Kind != token.INT {
				return true
			}

			name := ""
			switch t := lit.Type.(type) {
			case *ast.Ident:
				name = t.Name
			case *ast.SelectorExpr:
				name = t.Sel.Name
			}

			if migrated.MatchString(name) && !slices.Contains(migrations, name) {
				migrations = append(migrations, name)
			}

			return true
		})
	}

	for _, file := range pass.Files {
		name := filepath.Base(pass.Fset.Position(file.Pos()).Filename)
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if !isFunc || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}

			m := tested.FindStringSubmatch(fn.Name.Name)
			if len(m) != 3 {
				continue
			}

			if ending := "_v" + m[1] + "_to_v" + m[2] + "_test.go"; !strings.HasSuffix(name, ending) {
				pass.Reportf(fn.Name.Pos(), "%s is in %s - name the file for the versions it tests, ending %s", fn.Name.Name, name, ending)
			}
		}

		// a missing test has no line of its own, so it is reported once, at the top of the folder's first test file
		if name != first {
			continue
		}

		for _, migration := range migrations {
			if m := migrated.FindStringSubmatch(migration); len(m) == 3 && !hasTest[m[1]+" to "+m[2]] {
				pass.Reportf(file.Name.Pos(), "state migration %s has no test - add one named for its versions, such as TestAccCapybara_V%sToV%s_<provider version>", migration, m[1], m[2])
			}
		}
	}

	return nil, nil
}
