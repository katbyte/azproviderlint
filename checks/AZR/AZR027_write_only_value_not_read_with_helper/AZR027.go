// Package AZR027 defines an analyzer that reports a write-only value read the way an ordinary one is.
package AZR027

import (
	"go/ast"
	"go/constant"
	"reflect"
	"strconv"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks how a write-only value is read: Terraform keeps it out of the plan and state, so the usual ways of reading a property give it
// empty every time, and the value the user set is never sent.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR027",
	Doc:      "check that a write-only value is read with GetWriteOnly",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR027_write_only_value_not_read_with_helper/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// The ways of reading a property that never see a write-only value: by asking for it, and by asking whether it changed.
var (
	reads   = map[string]bool{"Get": true, "GetOk": true, "GetOkExists": true, "GetChange": true}
	changes = map[string]bool{"HasChange": true, "HasChanges": true, "HasChangeExcept": true, "HasChangesExcept": true}
)

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	// the package's write-only properties, by name
	writeOnly := map[string]bool{}
	insp.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil)}, func(n ast.Node) {
		kv, isPair := n.(*ast.KeyValueExpr)
		if !isPair {
			return
		}

		value := kv.Value
		if ref, isRef := value.(*ast.UnaryExpr); isRef {
			value = ref.X
		}

		lit, isLit := value.(*ast.CompositeLit)
		name := pass.TypesInfo.Types[kv.Key].Value
		if !isLit || !tf.IsSchemaHelperType(pass, lit, "Schema") || name == nil || name.Kind() != constant.String {
			return
		}

		for _, elt := range lit.Elts {
			if set, isSet := elt.(*ast.KeyValueExpr); isSet {
				if field, isName := set.Key.(*ast.Ident); isName && field.Name == "WriteOnly" && astx.IsTrueConstant(pass, set.Value) {
					writeOnly[constant.StringVal(name)] = true
				}
			}
		}
	})
	if len(writeOnly) == 0 {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.StructType)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			fn := astx.CalledFunc(pass, n)
			if fn == nil || (!reads[fn.Name()] && !changes[fn.Name()]) {
				return
			}

			// the property is the last part of a path to it
			for _, arg := range n.Args {
				path := pass.TypesInfo.Types[arg].Value
				if path == nil || path.Kind() != constant.String {
					continue
				}

				parts := strings.Split(constant.StringVal(path), ".")
				name := parts[len(parts)-1]
				if !writeOnly[name] {
					continue
				}

				if reads[fn.Name()] {
					pass.Reportf(arg.Pos(), "%q is write-only, so %s always gives it empty - read it with pluginsdk.GetWriteOnly", name, fn.Name())
				} else {
					pass.Reportf(arg.Pos(), "%q is write-only, so %s never sees it change - ask about %q", name, fn.Name(), name+"_version")
				}
			}

		case *ast.StructType:
			// a field of a typed model is filled the same way
			for _, field := range n.Fields.List {
				if field.Tag == nil {
					continue
				}

				tag, err := strconv.Unquote(field.Tag.Value)
				if name, _, _ := strings.Cut(reflect.StructTag(tag).Get("tfschema"), ","); err == nil && writeOnly[name] {
					pass.Reportf(field.Pos(), "%q is write-only, so this field is always empty - remove it, and read the value with pluginsdk.GetWriteOnly", name)
				}
			}
		}
	})

	return nil, nil
}
