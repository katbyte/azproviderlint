// Package AZR022 defines an analyzer that reports a read that saves the location as the API returned it.
package AZR022

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strconv"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a read normalises the location before saving it: the API hands back "West Europe" for a config's "westeurope", and saved
// as returned that is a change on every plan.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR022",
	Doc:      "check that a read normalises the location it saves",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR022_read_location_not_normalised/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// The property, and the package of helpers for it, share a name. The helpers spell normalise the American way.
const (
	property = "location"
	helper   = "Normalize" //nolint:misspell // the helper's own name
)

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	// a typed resource keeps its location in the field of its model tagged for the location property
	holdsLocation := func(t types.Type, field string) bool {
		if t == nil {
			return false
		}
		if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		model, isStruct := t.Underlying().(*types.Struct)
		for i := 0; isStruct && i < model.NumFields(); i++ {
			if model.Field(i).Name() == field {
				return strings.Split(reflect.StructTag(model.Tag(i)).Get("tfschema"), ",")[0] == property
			}
		}

		return false
	}

	check := func(value ast.Expr) {
		value = ast.Unparen(value)

		// a variable holds whatever was put in it earlier, and a constant is not from the API
		if _, isName := value.(*ast.Ident); isName || pass.TypesInfo.Types[value].Value != nil || pass.TypesInfo.TypeOf(value) == nil {
			return
		}

		// what is normalised is the value itself, or what a pointer.From around it points to
		inner := value
		if call, isCall := value.(*ast.CallExpr); isCall {
			fn := astx.CalledFunc(pass, call)
			if fn != nil && strings.Contains(fn.Name(), helper) {
				return
			}
			if fn != nil && fn.Name() == "From" && fn.Pkg() != nil && fn.Pkg().Name() == "pointer" && len(call.Args) == 1 {
				inner = call.Args[0]
			}
		}

		with := helper
		if _, isPointer := types.Unalias(pass.TypesInfo.TypeOf(inner)).(*types.Pointer); isPointer {
			with = helper + "Nilable"
		}

		d := analysis.Diagnostic{Pos: value.Pos(), End: value.End(), Message: property + " is saved as the API returned it - normalise it with " + property + "." + with}

		// the fix needs the file to import the location helpers already, under whatever name
		if file := astx.EnclosingFile(pass, value.Pos()); file != nil {
			for _, spec := range file.Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				src, read := astx.SourceText(pass, inner)
				if err != nil || !read || !strings.HasSuffix(path, "/location") || (spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".")) {
					continue
				}

				name := property
				if spec.Name != nil {
					name = spec.Name.Name
				}

				d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Normalise the location", TextEdits: []analysis.TextEdit{{Pos: value.Pos(), End: value.End(), NewText: []byte(name + "." + with + "(" + string(src) + ")")}}}}
			}
		}

		pass.Report(d)
	}

	declared := map[types.Object]*ast.FuncDecl{}
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		if decl, isDecl := n.(*ast.FuncDecl); isDecl && decl.Body != nil {
			declared[pass.TypesInfo.Defs[decl.Name]] = decl
		}
	})

	// a read, and each function of the package it uses: what a read saves is often set in a flatten function it hands the response to
	var reads []*ast.FuncDecl
	seen := map[*ast.FuncDecl]bool{}
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step == lifecycle.Read && !seen[decl] {
			reads, seen[decl] = append(reads, decl), true
		}
	}

	for i := 0; i < len(reads); i++ {
		ast.Inspect(reads[i].Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if used := declared[pass.TypesInfo.Uses[n]]; used != nil && !seen[used] {
					reads, seen[used] = append(reads, used), true
				}

			case *ast.CallExpr:
				// d.Set("location", ...)
				if fn := astx.CalledFunc(pass, n); fn == nil || fn.Name() != "Set" || len(n.Args) != 2 {
					return true
				}

				if key := pass.TypesInfo.Types[n.Args[0]].Value; key != nil && key.Kind() == constant.String && constant.StringVal(key) == property {
					check(n.Args[1])
				}

			case *ast.AssignStmt:
				// state.Location = ...
				if to, isField := n.Lhs[0].(*ast.SelectorExpr); len(n.Lhs) == 1 && len(n.Rhs) == 1 && isField && holdsLocation(pass.TypesInfo.TypeOf(to.X), to.Sel.Name) {
					check(n.Rhs[0])
				}

			case *ast.CompositeLit:
				// Model{Location: ...}
				for _, elt := range n.Elts {
					if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
						if field, isName := kv.Key.(*ast.Ident); isName && holdsLocation(pass.TypesInfo.TypeOf(n), field.Name) {
							check(kv.Value)
						}
					}
				}
			}

			return true
		})
	}

	return nil, nil
}
