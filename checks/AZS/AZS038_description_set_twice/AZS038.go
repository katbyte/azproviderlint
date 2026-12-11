// Package AZS038 defines an analyzer that reports a description set with both Description and MarkdownDescription.
package AZS038

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/description"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a description is set with one field where there is a choice, on a framework schema and a provider function, as two copies
// of it drift apart.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS038",
	Doc:      "check that a description is not set with both Description and MarkdownDescription",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS038_description_set_twice/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// in is where descriptions are looked at: everywhere when empty, or only in the places named.
var in = map[string]bool{}

func init() {
	Analyzer.Flags.Func("places", "where to look, out of "+strings.Join(description.Places, ", ")+"; repeat for each (default everywhere)", func(where string) error {
		if !slices.Contains(description.Places, where) {
			return fmt.Errorf("%q is not one of %s", where, strings.Join(description.Places, ", "))
		}

		in[where] = true

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	// a state migration's schema is what old state looked like, and no docs are made from it
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || strings.HasSuffix(pass.Fset.Position(lit.Pos()).Filename, "_test.go") {
			return
		}

		// the framework keeps its schema types in packages named schema, and a provider function's in one named function
		t := pass.TypesInfo.TypeOf(lit)
		if ptr, pointer := types.Unalias(t).(*types.Pointer); pointer {
			t = ptr.Elem()
		}

		named, ok := types.Unalias(t).(*types.Named)
		if !ok || named.Obj().Pkg() == nil || !strings.Contains(named.Obj().Pkg().Path(), "/terraform-plugin-") {
			return
		}
		if name := named.Obj().Pkg().Name(); name != "schema" && name != "function" {
			return
		}

		// the second of the two is reported, as it is the copy
		var set []*ast.KeyValueExpr
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if key, ok := kv.Key.(*ast.Ident); ok && (key.Name == "Description" || key.Name == "MarkdownDescription") {
					set = append(set, kv)
				}
			}
		}
		if len(set) != 2 {
			return
		}

		if place, holds := description.PlaceOf(pass, lit); len(in) > 0 && !in[place] && !in[holds] {
			return
		}

		pass.Reportf(set[1].Key.Pos(), "both Description and MarkdownDescription are set - keep one")
	})

	return nil, nil
}
