// Package AZR024 defines an analyzer that reports a resource's create that never checks whether the resource already exists.
package AZR024

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a resource's create looks for the resource first: Azure's create is also its update, so without the check Terraform
// quietly takes over, and overwrites, something it did not make.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR024",
	Doc:      "check that a resource's create checks for an existing resource",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR024_create_missing_existing_check/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	declared := map[types.Object]*ast.FuncDecl{}
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		if decl, isDecl := n.(*ast.FuncDecl); isDecl && decl.Body != nil {
			declared[pass.TypesInfo.Defs[decl.Name]] = decl
		}
	})

	// a create is reported when neither it nor a function of the package it uses returns the error that asks for an import
	check := func(create *ast.FuncDecl, with string) {
		seen, checks := map[*ast.FuncDecl]bool{}, false

		var walk func(decl *ast.FuncDecl)
		walk = func(decl *ast.FuncDecl) {
			if seen[decl] {
				return
			}
			seen[decl] = true

			ast.Inspect(decl.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					if used := declared[pass.TypesInfo.Uses[n]]; used != nil {
						walk(used)
					}

				case *ast.CallExpr:
					if fn := astx.CalledFunc(pass, n); fn != nil && (fn.Name() == "ResourceRequiresImport" || strings.HasPrefix(fn.Name(), "ImportAsExists")) {
						checks = true
					}
				}

				return !checks
			})
		}
		walk(create)

		if !checks {
			pass.Reportf(create.Name.Pos(), "this create never checks whether the resource already exists - look it up first, and when it is there return %s", with)
		}
	}

	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step == lifecycle.Create && decl.Recv != nil {
			check(decl, "metadata.ResourceRequiresImport(r.ResourceType(), id)")
		}
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		resource, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, resource, "Resource") {
			return
		}

		for _, elt := range resource.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			field, isName := kv.Key.(*ast.Ident)
			handler, isHandler := kv.Value.(*ast.Ident)
			if !isName || !isHandler || (field.Name != "Create" && field.Name != "CreateContext") {
				continue
			}

			if create := declared[pass.TypesInfo.Uses[handler]]; create != nil {
				check(create, "tf.ImportAsExistsError(...)")
			}
		}
	})

	return nil, nil
}
