// Package AZS030 defines an analyzer that reports a feature flag used inside a schema.
package AZS030

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks a schema for a field or property whose value uses a feature flag, straight or through a function written and called in place: the
// flag's two sides end up scattered through the schema, where one block after it could be deleted whole when the flag goes.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS030",
	Doc:      "check that a feature flag is not used inside a schema",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS030_feature_flag_in_schema/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// a state migration's schema has no business with a flag at all, which is another check's to say
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil)}, func(n ast.Node) {
		kv, isPair := n.(*ast.KeyValueExpr)
		if !isPair {
			return
		}

		// what is set is a field of a schema, or a property in a map of them; the plugin SDK and the framework both keep these in a package named schema
		what := ""
		if field, isName := kv.Key.(*ast.Ident); isName {
			if v, isField := pass.TypesInfo.Uses[field].(*types.Var); isField && v.IsField() && v.Pkg() != nil && v.Pkg().Name() == "schema" {
				what = field.Name
			}
		}

		if name := pass.TypesInfo.Types[kv.Key]; what == "" && name.Value != nil && name.Value.Kind() == constant.String && pass.TypesInfo.TypeOf(kv.Value) != nil {
			t := pass.TypesInfo.TypeOf(kv.Value)
			if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
				t = ptr.Elem()
			}

			if named, isNamed := types.Unalias(t).(*types.Named); isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg().Name() == "schema" {
				what = strconv.Quote(constant.StringVal(name.Value))
			}
		}
		if what == "" {
			return
		}

		// a block written out as the value has fields of its own, each looked at in its turn
		flag := ""
		ast.Inspect(kv.Value, func(n ast.Node) bool {
			if _, isBlock := n.(*ast.CompositeLit); isBlock || flag != "" {
				return false
			}

			inner, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}

			if fn := astx.CalledFunc(pass, inner); fn != nil && fn.Pkg() != nil && fn.Pkg().Name() == "features" {
				flag = "features." + fn.Name() + "()"
			}

			return true
		})
		if flag == "" {
			return
		}

		pass.Reportf(kv.Value.Pos(), "%s uses %s inside the schema - write what it will be, and set what it is now in one if block after the schema", what, flag)
	})

	return nil, nil
}
