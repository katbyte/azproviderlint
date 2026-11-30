// Package AZN002 defines an analyzer that reports a percentage whose name does not end in _percentage.
package AZN002

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks how a number property that is a percentage is named: ending in _percentage, so one is told at a glance from a count or a
// fraction and every property says it the same way.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN002",
	Doc:      "check that a percentage is named to end in _percentage",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN002_percentage_suffix/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// ending is a name that ends in the word some other way, and what comes before it.
var ending = regexp.MustCompile(`^(.+?)(?:_in)?_(?:percent|percentage|pct)$`)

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

		// a percentage is a number
		number := false
		switch named.Obj().Name() {
		case "Int64Attribute", "Int32Attribute", "Float64Attribute", "Float32Attribute", "NumberAttribute":
			number = true

		case "Schema":
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			if lit, isLit := value.(*ast.CompositeLit); isLit {
				for _, elt := range lit.Elts {
					if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
						if kind, isSelected := kv.Value.(*ast.SelectorExpr); isSelected {
							number = number || kind.Sel.Name == "TypeInt" || kind.Sel.Name == "TypeFloat"
						}
					}
				}
			}
		}

		// and is named by the word, whole or cut short, wherever it sits in the name
		if !number || !slices.ContainsFunc(strings.Split(name, "_"), func(word string) bool { return word == "percent" || word == "percentage" || word == "pct" }) || name == "percentage" || (strings.HasSuffix(name, "_percentage") && !strings.HasSuffix(name, "_in_percentage")) {
			return
		}

		// one that ends in the word some other way has a name to offer
		if m := ending.FindStringSubmatch(name); len(m) == 2 {
			pass.Reportf(key.Pos(), "%q is a percentage - name it %q", name, m[1]+"_percentage")

			return
		}

		pass.Reportf(key.Pos(), "%q is a percentage - name it to end in _percentage", name)
	})

	return nil, nil
}
