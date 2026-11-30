// Package AZR023 defines an analyzer that reports a resource's read that never marks the resource as gone.
package AZR023

import (
	"go/ast"
	"go/constant"
	"go/types"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a resource's read takes the resource out of state when Azure no longer has it: without that, something deleted outside
// Terraform is an error on every plan, where it should be a plan to create it again.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR023",
	Doc:      "check that a resource's read marks a missing resource as gone",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR023_read_missing_not_marked_gone/README.md",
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

	// a read is reported when neither it nor a function of the package it uses takes the resource out of state
	check := func(read *ast.FuncDecl, how string) {
		seen, marks := map[*ast.FuncDecl]bool{}, false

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
					fn := astx.CalledFunc(pass, n)
					if fn == nil {
						return true
					}

					// metadata.MarkAsGone(id), or d.SetId("")
					if fn.Name() == "MarkAsGone" {
						marks = true
					}

					if fn.Name() == "SetId" && len(n.Args) == 1 {
						if id := pass.TypesInfo.Types[n.Args[0]].Value; id != nil && id.Kind() == constant.String && constant.StringVal(id) == "" {
							marks = true
						}
					}
				}

				return !marks
			})
		}
		walk(read)

		if !marks {
			pass.Reportf(read.Name.Pos(), "this read never marks the resource as gone - when Azure no longer has it, %s", how)
		}
	}

	// a typed resource is told from a data source by having a create
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Read || decl.Recv == nil || len(decl.Recv.List) != 1 || pass.TypesInfo.TypeOf(decl.Recv.List[0].Type) == nil {
			continue
		}

		if create, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(decl.Recv.List[0].Type), true, pass.Pkg, lifecycle.Create); create != nil {
			check(decl, "return metadata.MarkAsGone(id)")
		}
	}

	// and so is a plugin SDK one
	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		resource, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, resource, "Resource") {
			return
		}

		creates := false
		var read *ast.FuncDecl
		for _, elt := range resource.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			field, isName := kv.Key.(*ast.Ident)
			if !isName {
				continue
			}

			switch field.Name {
			case "Create", "CreateContext":
				creates = true

			case "Read", "ReadContext":
				if handler, isName := kv.Value.(*ast.Ident); isName {
					read = declared[pass.TypesInfo.Uses[handler]]
				}
			}
		}

		if creates && read != nil {
			check(read, `call d.SetId("") and return nil`)
		}
	})

	return nil, nil
}
