// Package AZN007 defines an analyzer that reports a property checked as a resource ID whose name does not end in _id.
package AZN007

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks how a property that takes another resource's ID is named: ending in _id, so a config's author knows to hand it an ID and not
// a name.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN007",
	Doc:      "check that a property validated as a resource ID is named to end in _id",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN007_resource_id_suffix/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// validator is how a function that checks an ID ends its name: SubnetID, ResourceIDOrEmpty. One that ends UUID or GUID checks something else.
var validator = regexp.MustCompile(`^(?:.*[^U])?ID(?:OrEmpty)?$`)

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

		if ref, isRef := value.(*ast.UnaryExpr); isRef {
			value = ref.X
		}

		lit, isLit := value.(*ast.CompositeLit)
		if !isLit {
			return
		}

		// a check says it is for an ID in its name: commonids.ValidateSubnetID, azure.ValidateResourceIDOrEmpty, or SubnetID in a package named validate
		checksID := func(check ast.Expr) bool {
			found := false
			ast.Inspect(check, func(n ast.Node) bool {
				if used, isName := n.(*ast.Ident); isName {
					if fn, isFunc := pass.TypesInfo.Uses[used].(*types.Func); isFunc && fn.Pkg() != nil && validator.MatchString(fn.Name()) && (strings.HasPrefix(fn.Name(), "Validate") || fn.Pkg().Name() == "validate") {
						found = true
					}
				}

				return !found
			})

			return found
		}

		// the property itself may be checked, or each value of a list or set of plain values
		own, each := false, false
		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			field, isName := kv.Key.(*ast.Ident)
			if !isName {
				continue
			}

			switch field.Name {
			case "ValidateFunc", "Validators":
				own = checksID(kv.Value)

			case "Elem":
				held := kv.Value
				if ref, isRef := held.(*ast.UnaryExpr); isRef {
					held = ref.X
				}

				if plain, isPlain := held.(*ast.CompositeLit); isPlain && tf.IsSchemaHelperType(pass, plain, "Schema") {
					each = checksID(plain)
				}
			}
		}

		switch {
		case own && name != "id" && !strings.HasSuffix(name, "_id"):
			pass.Reportf(key.Pos(), "%q is checked as a resource ID - name it %q", name, name+"_id")

		case each && name != "ids" && !strings.HasSuffix(name, "_ids"):
			pass.Reportf(key.Pos(), "%q holds values checked as resource IDs - name it %q", name, strings.TrimSuffix(name, "s")+"_ids")
		}
	})

	return nil, nil
}
