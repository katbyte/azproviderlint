// Package AZR019 defines an analyzer that reports a property that can be changed in place but that the resource's update never looks at.
package AZR019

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

// Analyzer checks each property the user sets against the resource's update: one that is not ForceNew is planned as a change in place, so an
// update that never looks at it applies nothing, reports success, and plans the same change again.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR019",
	Doc:      "check that every property the user sets is ForceNew or handled in update",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR019_argument_not_handled_in_update/README.md",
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

	// The properties a function looks at, itself or in the package's functions it uses: every piece of text it names, cut at the first dot so a
	// path names its property, and every field of a typed model it reads, by the property the field is tagged for.
	looksAt := func(update *ast.FuncDecl) map[string]bool {
		seen, names := map[*ast.FuncDecl]bool{}, map[string]bool{}

		var read func(decl *ast.FuncDecl)
		read = func(decl *ast.FuncDecl) {
			if seen[decl] {
				return
			}
			seen[decl] = true

			ast.Inspect(decl.Body, func(n ast.Node) bool {
				if e, isExpr := n.(ast.Expr); isExpr {
					if text := pass.TypesInfo.Types[e].Value; text != nil && text.Kind() == constant.String {
						names[strings.Split(constant.StringVal(text), ".")[0]] = true
					}
				}

				switch n := n.(type) {
				case *ast.Ident:
					if used := declared[pass.TypesInfo.Uses[n]]; used != nil {
						read(used)
					}

				case *ast.SelectorExpr:
					selected := pass.TypesInfo.Selections[n]
					if selected == nil || selected.Kind() != types.FieldVal {
						return true
					}

					// the field is the last step of the path from what it is selected on
					t := selected.Recv()
					for i, at := range selected.Index() {
						if ptr, isPointer := types.Unalias(t).Underlying().(*types.Pointer); isPointer {
							t = ptr.Elem()
						}

						model, isStruct := t.Underlying().(*types.Struct)
						if !isStruct {
							break
						}

						if i == len(selected.Index())-1 {
							names[strings.Split(reflect.StructTag(model.Tag(at)).Get("tfschema"), ",")[0]] = true
						}
						t = model.Field(at).Type()
					}
				}

				return true
			})
		}
		read(update)

		return names
	}

	// the properties are the first map of them written out in whatever gives the schema
	check := func(schema ast.Node, update *ast.FuncDecl) {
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

		var names map[string]bool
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
			if !isLit || !tf.IsSchemaHelperType(pass, lit, "Schema") || name == nil || name.Kind() != constant.String {
				continue
			}

			fields := map[string]ast.Expr{}
			for _, elt := range lit.Elts {
				if set, isPair := elt.(*ast.KeyValueExpr); isPair {
					if field, isName := set.Key.(*ast.Ident); isName {
						fields[field.Name] = set.Value
					}
				}
			}

			// a ForceNew that is not written as true may still be true
			if (!astx.IsTrueConstant(pass, fields["Required"]) && !astx.IsTrueConstant(pass, fields["Optional"])) || fields["ForceNew"] != nil && pass.TypesInfo.Types[fields["ForceNew"]].Value == nil || astx.IsTrueConstant(pass, fields["ForceNew"]) {
				continue
			}

			if names == nil {
				names = looksAt(update)
			}

			if !names[constant.StringVal(name)] {
				pass.Reportf(kv.Key.Pos(), "%q can be changed in place but update never looks at it - handle it there, or set ForceNew", constant.StringVal(name))
			}
		}
	}

	// a typed resource's schema is what its Arguments method gives
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Update || decl.Recv == nil || len(decl.Recv.List) != 1 || pass.TypesInfo.TypeOf(decl.Recv.List[0].Type) == nil {
			continue
		}

		arguments, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(decl.Recv.List[0].Type), true, pass.Pkg, "Arguments")
		if schema := declared[arguments]; schema != nil {
			check(schema.Body, decl)
		}
	}

	// a plugin SDK resource names its schema and its update side by side
	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		resource, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, resource, "Resource") {
			return
		}

		var schema ast.Node
		var update *ast.FuncDecl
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

			case "Update", "UpdateContext":
				if handler, isName := kv.Value.(*ast.Ident); isName {
					update = declared[pass.TypesInfo.Uses[handler]]
				}
			}
		}

		if schema != nil && update != nil {
			check(schema, update)
		}
	})

	return nil, nil
}
