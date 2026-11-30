// Package AZR020 defines an analyzer that reports a property that the resource's read never sets into state.
package AZR020

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks each property of a resource or data source against its read: one the read never sets keeps whatever state already had, so a
// change made outside Terraform is never seen, and an import leaves it empty.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR020",
	Doc:      "check that read sets every property into state",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR020_property_not_set_in_read/README.md",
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

	// the property a field of a typed model is tagged for
	tagged := func(t types.Type, field string) string {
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

	// The properties a read sets, itself or in the package's functions it uses: by name with Set, or by giving a value to the field of a typed
	// model tagged for it. A Set whose name cannot be read may set anything, so nothing is known.
	setBy := func(read *ast.FuncDecl) map[string]bool {
		seen, names, known := map[*ast.FuncDecl]bool{}, map[string]bool{}, true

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
					if fn := astx.CalledFunc(pass, n); fn == nil || fn.Name() != "Set" || len(n.Args) != 2 {
						return true
					}

					if name := pass.TypesInfo.Types[n.Args[0]].Value; name != nil && name.Kind() == constant.String {
						names[constant.StringVal(name)] = true
					} else {
						known = false
					}

				case *ast.AssignStmt:
					for _, to := range n.Lhs {
						if field, isField := to.(*ast.SelectorExpr); isField && pass.TypesInfo.TypeOf(field.X) != nil {
							names[tagged(pass.TypesInfo.TypeOf(field.X), field.Sel.Name)] = true
						}
					}

				case *ast.CompositeLit:
					for _, elt := range n.Elts {
						if kv, isPair := elt.(*ast.KeyValueExpr); isPair && pass.TypesInfo.TypeOf(n) != nil {
							if field, isName := kv.Key.(*ast.Ident); isName {
								names[tagged(pass.TypesInfo.TypeOf(n), field.Name)] = true
							}
						}
					}
				}

				return true
			})
		}
		walk(read)

		if !known {
			return nil
		}

		return names
	}

	// the properties are the first map of them written out in whatever gives the schema
	check := func(schema ast.Node, read *ast.FuncDecl) {
		var properties *ast.CompositeLit
		ast.Inspect(schema, func(n ast.Node) bool {
			if lit, isLit := n.(*ast.CompositeLit); isLit && properties == nil && pass.TypesInfo.TypeOf(lit) != nil {
				if _, isMap := pass.TypesInfo.TypeOf(lit).Underlying().(*types.Map); isMap {
					properties = lit
				}
			}

			return properties == nil
		})
		if properties == nil {
			return
		}

		names := setBy(read)
		if names == nil {
			return
		}

		for _, elt := range properties.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			value := kv.Value
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			lit, isLit := value.(*ast.CompositeLit)
			name := pass.TypesInfo.Types[kv.Key].Value
			if !isLit || !tf.IsSchemaHelperType(pass, lit, "Schema") || name == nil || name.Kind() != constant.String || names[constant.StringVal(name)] {
				continue
			}

			// a write-only value is never saved, and a secret is not handed back by the API, so state keeps the one it was given
			kept := false
			for _, elt := range lit.Elts {
				if set, isPair := elt.(*ast.KeyValueExpr); isPair {
					if field, isName := set.Key.(*ast.Ident); isName && (field.Name == "WriteOnly" || field.Name == "Sensitive") {
						kept = kept || astx.IsTrueConstant(pass, set.Value)
					}
				}
			}

			if !kept {
				pass.Reportf(kv.Key.Pos(), "%q is never set in read - set it into state there, so a change made outside Terraform is seen", constant.StringVal(name))
			}
		}
	}

	// a typed resource's schema is what its Arguments and Attributes methods give
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Read || decl.Recv == nil || len(decl.Recv.List) != 1 || pass.TypesInfo.TypeOf(decl.Recv.List[0].Type) == nil {
			continue
		}

		for _, method := range []string{"Arguments", "Attributes"} {
			gives, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(decl.Recv.List[0].Type), true, pass.Pkg, method)
			if schema := declared[gives]; schema != nil {
				check(schema.Body, decl)
			}
		}
	}

	// a plugin SDK resource names its schema and its read side by side
	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		resource, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, resource, "Resource") {
			return
		}

		var schema ast.Node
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
			case "Schema":
				schema = kv.Value
				if call, isCall := kv.Value.(*ast.CallExpr); isCall {
					if from := declared[astx.CalledFunc(pass, call)]; from != nil {
						schema = from.Body
					}
				}

			case "Read", "ReadContext":
				if handler, isName := kv.Value.(*ast.Ident); isName {
					read = declared[pass.TypesInfo.Uses[handler]]
				}
			}
		}

		if schema != nil && read != nil {
			check(schema, read)
		}
	})

	return nil, nil
}
