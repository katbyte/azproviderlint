// Package AZM004 defines an analyzer that reports a state migration kept in a file that is not named for the versions it goes between.
package AZM004

import (
	"go/ast"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
)

// Analyzer checks that a state migration's file says which versions it goes between, so the migrations of a resource sort in order and the one
// for a version is found by its name.
var Analyzer = &analysis.Analyzer{
	Name: "AZM004",
	Doc:  "check that a state migration's file is named for the versions it goes between",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZM/AZM004_migration_file_name/README.md",
	Run:  run,
}

// prefix is whether a file has its resource's name in front of its versions: capybara_v0_to_v1.go, where the default is v0_to_v1.go.
var prefix bool

func init() {
	Analyzer.Flags.BoolVar(&prefix, "resource-prefix", false, "want the resource's name in front of the versions, as in capybara_v0_to_v1.go (default is the versions alone, v0_to_v1.go)")
}

// versions are the two versions a state migration's type is named for, as in CapybaraV0ToV1; some are written V0toV1.
var versions = regexp.MustCompile(`V(\d+)[Tt]oV(\d+)$`)

func run(pass *analysis.Pass) (any, error) {
	if !tf.InStateMigration(pass) {
		return nil, nil
	}

	for _, file := range pass.Files {
		name := filepath.Base(pass.Fset.Position(file.Pos()).Filename)
		for _, decl := range file.Decls {
			gen, isGen := decl.(*ast.GenDecl)
			if !isGen {
				continue
			}

			for _, spec := range gen.Specs {
				declared, isType := spec.(*ast.TypeSpec)
				if !isType {
					continue
				}

				m := versions.FindStringSubmatch(declared.Name.Name)
				if len(m) != 3 {
					continue
				}

				// the folder already says which resource it is, so the versions are the whole name unless a name in front is asked for
				want := "v" + m[1] + "_to_v" + m[2] + ".go"
				switch {
				case prefix && !strings.HasSuffix(name, "_"+want):
					pass.Reportf(declared.Name.Pos(), "state migration %s is in %s - name the file for its versions, ending _%s", declared.Name.Name, name, want)

				case !prefix && name != want:
					pass.Reportf(declared.Name.Pos(), "state migration %s is in %s - name the file for its versions, %s", declared.Name.Name, name, want)
				}
			}
		}
	}

	return nil, nil
}
