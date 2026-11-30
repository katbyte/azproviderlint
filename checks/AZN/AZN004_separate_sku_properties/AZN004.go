// Package AZN004 defines an analyzer that reports SKU details kept in separate sku_ properties.
package AZN004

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

// Analyzer checks a property's name for a leading sku_: the parts of a SKU belong in one sku property, or one sku block when there are several,
// which is where every other resource keeps them.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN004",
	Doc:      "check that SKU details are one sku property or block, not separate sku_ properties",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN004_separate_sku_properties/README.md",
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

		if part, found := strings.CutPrefix(name, "sku_"); found && part != "" {
			pass.Reportf(key.Pos(), "%q keeps part of the SKU in a property of its own - use one sku property, or a sku block with %q in it", name, part)
		}
	})

	return nil, nil
}
