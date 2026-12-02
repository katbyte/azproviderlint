// Package AZS036 defines an analyzer that reports the model field of a deprecated property that is not tagged as removed in the next major version.
package AZS036

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strconv"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the model of a typed resource against its deprecated properties: a deprecated property leaves the schema in the next major
// version, and a field still decoded for it then fails every plan.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS036",
	Doc:      "check that the model field of a deprecated property is tagged removedInNextMajorVersion",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS036_removed_property_field_not_tagged/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const removed = "removedInNextMajorVersion"

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	// the package's functions, and its struct types as they are written
	declared, written := map[types.Object]*ast.FuncDecl{}, map[types.Type]*ast.StructType{}
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.TypeSpec)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				declared[pass.TypesInfo.Defs[n.Name]] = n
			}

		case *ast.TypeSpec:
			if fields, isStruct := n.Type.(*ast.StructType); isStruct && pass.TypesInfo.Defs[n.Name] != nil {
				written[pass.TypesInfo.Defs[n.Name].Type()] = fields
			}
		}
	})

	// a typed resource gives its schema with Arguments and its model with ModelObject
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		arguments, isDecl := n.(*ast.FuncDecl)
		if !isDecl || arguments.Body == nil || arguments.Name.Name != "Arguments" || arguments.Recv == nil || len(arguments.Recv.List) != 1 || pass.TypesInfo.TypeOf(arguments.Recv.List[0].Type) == nil {
			return
		}

		gives, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(arguments.Recv.List[0].Type), true, pass.Pkg, "ModelObject")
		if declared[gives] == nil {
			return
		}

		// The deprecated properties, at any depth, in Arguments and the package's functions it uses: named where a map of them is written out, or
		// where one is added to the map by name.
		seen, deprecated := map[*ast.FuncDecl]bool{}, map[string]bool{}

		var walk func(decl *ast.FuncDecl)
		walk = func(decl *ast.FuncDecl) {
			if seen[decl] {
				return
			}
			seen[decl] = true

			ast.Inspect(decl.Body, func(n ast.Node) bool {
				var name, value ast.Expr
				switch n := n.(type) {
				case *ast.Ident:
					if used := declared[pass.TypesInfo.Uses[n]]; used != nil {
						walk(used)
					}

				case *ast.KeyValueExpr:
					name, value = n.Key, n.Value

				case *ast.AssignStmt:
					if to, isIndex := n.Lhs[0].(*ast.IndexExpr); isIndex && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						name, value = to.Index, n.Rhs[0]
					}
				}
				if name == nil {
					return true
				}

				if ref, isRef := value.(*ast.UnaryExpr); isRef {
					value = ref.X
				}

				lit, isLit := value.(*ast.CompositeLit)
				text := pass.TypesInfo.Types[name].Value
				if !isLit || !tf.IsSchemaHelperType(pass, lit, "Schema") || text == nil || text.Kind() != constant.String {
					return true
				}

				for _, elt := range lit.Elts {
					if set, isSet := elt.(*ast.KeyValueExpr); isSet {
						if field, isName := set.Key.(*ast.Ident); isName && field.Name == "Deprecated" {
							deprecated[constant.StringVal(text)] = true
						}
					}
				}

				return true
			})
		}
		walk(arguments)

		if len(deprecated) == 0 {
			return
		}

		// the model is the struct ModelObject writes out, and the structs of this package its fields hold
		var models []*ast.StructType
		ast.Inspect(declared[gives].Body, func(n ast.Node) bool {
			if lit, isLit := n.(*ast.CompositeLit); isLit && pass.TypesInfo.TypeOf(lit) != nil && written[pass.TypesInfo.TypeOf(lit)] != nil {
				models = append(models, written[pass.TypesInfo.TypeOf(lit)])
			}

			return true
		})

		checked := map[*ast.StructType]bool{}
		for len(models) > 0 {
			model := models[0]
			models = models[1:]
			if checked[model] {
				continue
			}
			checked[model] = true

			for _, field := range model.Fields.List {
				// a block's own model is under the list, or the pointer, that holds it
				held := pass.TypesInfo.TypeOf(field.Type)
				for held != nil {
					switch of := types.Unalias(held).(type) {
					case *types.Slice:
						held = of.Elem()

						continue

					case *types.Pointer:
						held = of.Elem()

						continue
					}

					break
				}
				if inner := written[held]; inner != nil {
					models = append(models, inner)
				}

				if field.Tag == nil {
					continue
				}

				tag, err := strconv.Unquote(field.Tag.Value)
				name, options, _ := strings.Cut(reflect.StructTag(tag).Get("tfschema"), ",")
				if err != nil || !deprecated[name] || strings.Contains(strings.ToLower(options), strings.ToLower(removed)) {
					continue
				}

				pass.Report(analysis.Diagnostic{Pos: field.Tag.Pos(), End: field.Tag.End(), Message: `"` + name + `" is deprecated, so its field must be tagged ` + removed + " - without it the field is still decoded once the property is gone", SuggestedFixes: []analysis.SuggestedFix{{Message: "Add the " + removed + " tag", TextEdits: []analysis.TextEdit{{Pos: field.Tag.Pos(), End: field.Tag.End(), NewText: []byte(strings.Replace(field.Tag.Value, `tfschema:"`+name, `tfschema:"`+name+","+removed, 1))}}}}})
			}
		}
	})

	return nil, nil
}
