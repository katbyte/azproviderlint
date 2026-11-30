// Package AZN006 defines an analyzer that reports a property checked as base64 whose name does not end in _base64.
package AZN006

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks how a property that must be base64 is named: ending in _base64, so a config's author knows to encode the value without
// finding out from a failed plan.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN006",
	Doc:      "check that a property validated as base64 is named to end in _base64",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN006_base64_suffix/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// a state migration's schema is what old state looked like, names and all
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		// a property is named where a map of them is written out, and where one is added to a map later
		var key, value ast.Expr
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			key, value = n.Key, n.Value

		case *ast.AssignStmt:
			if at, isIndex := n.Lhs[0].(*ast.IndexExpr); len(n.Lhs) == 1 && len(n.Rhs) == 1 && isIndex {
				key, value = at.Index, n.Rhs[0]
			}
		}
		if value == nil || pass.TypesInfo.TypeOf(value) == nil {
			return
		}

		// the plugin SDK and the framework both keep their schema types in a package named schema
		t := pass.TypesInfo.TypeOf(value)
		if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		named, isNamed := types.Unalias(t).(*types.Named)
		called := pass.TypesInfo.Types[key]
		if !isNamed || named.Obj().Pkg() == nil || named.Obj().Pkg().Name() != "schema" || (named.Obj().Name() != "Schema" && !strings.HasSuffix(named.Obj().Name(), "Attribute") && !strings.HasSuffix(named.Obj().Name(), "Block")) || called.Value == nil || called.Value.Kind() != constant.String {
			return
		}

		name := constant.StringVal(called.Value)

		// what a property is checked against says what it holds
		if ref, isRef := value.(*ast.UnaryExpr); isRef {
			value = ref.X
		}

		lit, isLit := value.(*ast.CompositeLit)
		if !isLit || name == "base64" || strings.HasSuffix(name, "_base64") {
			return
		}

		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			if field, isName := kv.Key.(*ast.Ident); !isName || (field.Name != "ValidateFunc" && field.Name != "Validators") {
				continue
			}

			encoded := false
			ast.Inspect(kv.Value, func(n ast.Node) bool {
				if used, isName := n.(*ast.Ident); isName {
					if fn, isFunc := pass.TypesInfo.Uses[used].(*types.Func); isFunc && strings.Contains(fn.Name(), "Base64") {
						encoded = true
					}
				}

				return !encoded
			})

			if encoded {
				pass.Reportf(key.Pos(), "%q is checked as base64 - name it %q", name, name+"_base64")
			}
		}
	})

	return nil, nil
}
