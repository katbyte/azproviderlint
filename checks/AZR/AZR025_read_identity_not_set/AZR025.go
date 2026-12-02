// Package AZR025 defines an analyzer that reports the read of a resource with an identity that never sets the identity.
package AZR025

import (
	"go/ast"
	"go/types"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that the read of a resource with a resource identity saves the identity: a resource already in state only gets one when it is
// next read, and Terraform fails a read that leaves a declared identity unset.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR025",
	Doc:      "check that the read of a resource with an identity sets the identity",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR025_read_identity_not_set/README.md",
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

	// a read is reported when neither it nor a function of the package it uses sets the identity
	check := func(read *ast.FuncDecl, data string) {
		seen, sets := map[*ast.FuncDecl]bool{}, false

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
					if fn := astx.CalledFunc(pass, n); fn != nil && fn.Name() == "SetResourceIdentityData" {
						sets = true
					}
				}

				return !sets
			})
		}
		walk(read)

		if !sets {
			pass.Reportf(read.Name.Pos(), "this resource has an identity that its read never sets - call pluginsdk.SetResourceIdentityData(%s, id)", data)
		}
	}

	// a typed resource has an identity when it has an Identity method
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Read || decl.Recv == nil || len(decl.Recv.List) != 1 || pass.TypesInfo.TypeOf(decl.Recv.List[0].Type) == nil {
			continue
		}

		if identity, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(decl.Recv.List[0].Type), true, pass.Pkg, "Identity"); identity != nil {
			check(decl, "metadata.ResourceData")
		}
	}

	// a plugin SDK one when it sets Identity
	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		resource, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, resource, "Resource") {
			return
		}

		identity := false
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
			case "Identity":
				identity = !astx.IsNilValue(pass, kv.Value)

			case "Read", "ReadContext":
				if handler, isName := kv.Value.(*ast.Ident); isName {
					read = declared[pass.TypesInfo.Uses[handler]]
				}
			}
		}

		if identity && read != nil {
			check(read, "d")
		}
	})

	return nil, nil
}
