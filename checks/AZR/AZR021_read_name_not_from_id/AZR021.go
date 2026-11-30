// Package AZR021 defines an analyzer that reports a read that takes the name or resource group from the API's response.
package AZR021

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks where a read gets the name and resource group it saves: the ID holds them as Terraform was given them, while the API may hand
// them back in another case, or not at all, which is a change on every plan.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR021",
	Doc:      "check that read takes the name and resource group from the ID, not the response",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR021_read_name_not_from_id/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// fromID are the properties the ID is made of.
var fromID = []string{"name", "resource_group_name"}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	// the property a field of a typed model is tagged for
	tagged := func(t types.Type, field string) string {
		if t == nil {
			return ""
		}
		if ptr, isPointer := types.Unalias(t).Underlying().(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		model, isStruct := t.Underlying().(*types.Struct)
		for i := 0; isStruct && i < model.NumFields(); i++ {
			if model.Field(i).Name() == field {
				return strings.Split(reflect.StructTag(model.Tag(i)).Get("tfschema"), ",")[0]
			}
		}

		return ""
	}

	check := func(property string, value ast.Expr) {
		if !slices.Contains(fromID, property) {
			return
		}

		// the value itself, under a pointer.From or a * around it
		value = ast.Unparen(value)
		if call, isCall := value.(*ast.CallExpr); isCall && len(call.Args) == 1 {
			if fn := astx.CalledFunc(pass, call); fn != nil && fn.Name() == "From" && fn.Pkg() != nil && fn.Pkg().Name() == "pointer" {
				value = ast.Unparen(call.Args[0])
			}
		}
		if behind, isPointer := value.(*ast.StarExpr); isPointer {
			value = ast.Unparen(behind.X)
		}

		// A field of something another package declares is what the API sent back, unless that something is an ID, which can write itself
		// out. The provider's own models and what the config holds are its own package's.
		field, isField := value.(*ast.SelectorExpr)
		if !isField {
			return
		}

		selected := pass.TypesInfo.Selections[field]
		if selected == nil || selected.Kind() != types.FieldVal || selected.Obj().Pkg() == pass.Pkg {
			return
		}

		if id, _, _ := types.LookupFieldOrMethod(selected.Recv(), true, pass.Pkg, "ID"); id != nil {
			return
		}

		pass.Reportf(value.Pos(), "%q is taken from the API's response - take it from the ID, which holds it as Terraform was given it", property)
	}

	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Read {
			continue
		}

		ast.Inspect(decl.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				// d.Set("name", ...)
				if fn := astx.CalledFunc(pass, n); fn == nil || fn.Name() != "Set" || len(n.Args) != 2 {
					return true
				}

				if key := pass.TypesInfo.Types[n.Args[0]].Value; key != nil && key.Kind() == constant.String {
					check(constant.StringVal(key), n.Args[1])
				}

			case *ast.AssignStmt:
				// state.Name = ...
				if to, isField := n.Lhs[0].(*ast.SelectorExpr); len(n.Lhs) == 1 && len(n.Rhs) == 1 && isField {
					check(tagged(pass.TypesInfo.TypeOf(to.X), to.Sel.Name), n.Rhs[0])
				}

			case *ast.CompositeLit:
				// Model{Name: ...}
				for _, elt := range n.Elts {
					if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
						if field, isName := kv.Key.(*ast.Ident); isName {
							check(tagged(pass.TypesInfo.TypeOf(n), field.Name), kv.Value)
						}
					}
				}
			}

			return true
		})
	}

	return nil, nil
}
