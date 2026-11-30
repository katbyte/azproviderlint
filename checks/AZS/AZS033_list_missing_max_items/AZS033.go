// Package AZS033 defines an analyzer that reports a list or set of plain values the user sets that has no MaxItems.
package AZS033

import (
	"go/ast"
	"go/constant"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/property"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a list or set of plain values says how many it takes: with no limit, one value too many gets through the plan and is
// turned down by the API part way through an apply.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS033",
	Doc:      "check that a list or set of plain values the user sets has a MaxItems",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS033_list_missing_max_items/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.WithStack([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		lit, isLit := n.(*ast.CompositeLit)
		if !isLit || !push || !tf.IsSchemaHelperType(pass, lit, "Schema") {
			return true
		}

		fields := map[string]ast.Expr{}
		for _, elt := range lit.Elts {
			if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
				if field, isName := kv.Key.(*ast.Ident); isName {
					fields[field.Name] = kv.Value
				}
			}
		}

		kind := ""
		switch t := fields["Type"].(type) {
		case *ast.Ident:
			kind = t.Name
		case *ast.SelectorExpr:
			kind = t.Sel.Name
		}

		// plain values are a schema of their own; a block's are a resource, and how many blocks is another matter
		values := fields["Elem"]
		if ref, isRef := values.(*ast.UnaryExpr); isRef {
			values = ref.X
		}

		plain, isPlain := values.(*ast.CompositeLit)
		if (kind != "TypeList" && kind != "TypeSet") || !isPlain || !tf.IsSchemaHelperType(pass, plain, "Schema") || property.IsSet(pass, fields["MaxItems"]) {
			return true
		}

		if !astx.IsTrueConstant(pass, fields["Required"]) && !astx.IsTrueConstant(pass, fields["Optional"]) {
			return true
		}

		// it is named by the key its schema sits under
		at := len(stack) - 2
		for at >= 0 {
			if _, isRef := stack[at].(*ast.UnaryExpr); !isRef {
				break
			}
			at--
		}

		what := map[string]string{"TypeList": "list", "TypeSet": "set"}[kind]
		if parent, isPair := stack[max(at, 0)].(*ast.KeyValueExpr); isPair {
			if name := pass.TypesInfo.Types[parent.Key]; name.Value != nil && name.Value.Kind() == constant.String {
				pass.Reportf(parent.Key.Pos(), "%s %q has no MaxItems - set how many the API accepts", what, constant.StringVal(name.Value))

				return true
			}
		}

		pass.Reportf(lit.Pos(), "%s has no MaxItems - set how many the API accepts", what)

		return true
	})

	return nil, nil
}
