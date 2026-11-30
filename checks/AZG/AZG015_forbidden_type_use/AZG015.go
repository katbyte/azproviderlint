// Package AZG015 defines an analyzer that reports a type being used by a package that is not allowed to use it.
package AZG015

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/pkgpath"
)

// Analyzer checks that a type the settings name is used only by the packages they allow, such as the struct holding every service's client,
// which a provider wants its resources to stop reaching into. Naming the type is a use, and so is reading a field or calling a method of one.
var Analyzer = &analysis.Analyzer{
	Name: "AZG015",
	Doc:  "check that a type is only used by the packages allowed to",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZG/AZG015_forbidden_type_use/README.md",
	Run:  run,
}

// ban is one thing the settings ask for: each Type, written as its package's import path, a dot and its name, may be used only by the packages
// in Allow and the one that declares it. An Allow path ending in /... takes in everything under it. Instead is what to say to use in the
// type's place, and Tests is whether test files are checked, which they are unless it says not.
type ban struct {
	Type    []string `json:"type"`
	Allow   []string `json:"allow"`
	Instead string   `json:"instead"`
	Tests   bool     `json:"tests"`
}

// bans is everything the settings ask for. With none, nothing is checked.
var bans []ban

func init() {
	Analyzer.Flags.Init("AZG015", flag.ContinueOnError)
	Analyzer.Flags.Func("rule", `a type and who may use it, as JSON: {"type": [import/path.Name], "allow": [packages that may use them, a path ending in /... taking in everything under it], "instead": "what to use in its place", "tests": false to leave tests alone}; repeat for each`, func(value string) error {
		b := ban{Tests: true}
		decoder := json.NewDecoder(bytes.NewReader([]byte(value)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&b); err != nil {
			return err
		}

		// a type is its package's import path, a dot and its name, so the last dot comes after the last slash and has a name after it
		unnamed := func(name string) bool {
			dot := strings.LastIndex(name, ".")

			return dot <= strings.LastIndex(name, "/") || dot == 0 || dot == len(name)-1
		}
		if len(b.Type) == 0 || slices.ContainsFunc(b.Type, unnamed) || slices.ContainsFunc(b.Allow, func(dir string) bool { return dir == "" || strings.HasSuffix(dir, "/") }) {
			return errors.New("a rule needs type, a list of types each written as import/path.Name, and allow takes import paths with no slash on the end")
		}
		bans = append(bans, b)

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	if len(bans) == 0 {
		return nil, nil
	}

	// a _test package belongs to the folder of the package it tests
	here := strings.TrimSuffix(pass.Pkg.Path(), "_test")

	for _, file := range pass.Files {
		test := strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go")

		// what to report for a use of the type here, when this file is not allowed it
		forbidden := func(name *types.TypeName) (string, bool) {
			if name == nil || name.Pkg() == nil || name.Pkg().Path() == here {
				return "", false
			}

			for _, b := range bans {
				if !slices.Contains(b.Type, name.Pkg().Path()+"."+name.Name()) || (test && !b.Tests) || pkgpath.Among(here, b.Allow) {
					continue
				}

				message := name.Pkg().Name() + "." + name.Name() + " must not be used here"
				if b.Instead != "" {
					message += ": " + b.Instead
				}

				return message, true
			}

			return "", false
		}

		// reported is where the last report ends, so the type named inside an expression already reported is not reported again
		var reported token.Pos
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				// a field or a method of a value of the type, which needs no mention of the type's name
				var name *types.TypeName
				if selection, ok := pass.TypesInfo.Selections[n]; ok {
					of := types.Unalias(selection.Recv())
					if pointer, ok := of.(*types.Pointer); ok {
						of = types.Unalias(pointer.Elem())
					}

					if named, ok := of.(*types.Named); ok {
						name = named.Obj()
					}
				} else {
					name, _ = pass.TypesInfo.Uses[n.Sel].(*types.TypeName)
				}

				if message, ok := forbidden(name); ok && n.Pos() >= reported {
					pass.Report(analysis.Diagnostic{Pos: n.Pos(), End: n.End(), Message: message})
					reported = n.End()
				}

			case *ast.Ident:
				name, _ := pass.TypesInfo.Uses[n].(*types.TypeName)
				if message, ok := forbidden(name); ok && n.Pos() >= reported {
					pass.Report(analysis.Diagnostic{Pos: n.Pos(), End: n.End(), Message: message})
					reported = n.End()
				}
			}

			return true
		})
	}

	return nil, nil
}
