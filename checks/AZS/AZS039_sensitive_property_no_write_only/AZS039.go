// Package AZS039 defines an analyzer that reports a sensitive property the user sets that has no write-only property beside it.
package AZS039

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a sensitive value the user sets can also be set write-only. Terraform keeps a sensitive value in state, where anyone who can
// read the state can read it; a write-only one is sent and never kept.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS039",
	Doc:      "check that a sensitive property the user sets has a write-only property beside it",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS039_sensitive_property_no_write_only/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Nodes([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node, push bool) bool {
		lit, isLit := n.(*ast.CompositeLit)
		if !push || !isLit || strings.HasSuffix(pass.Fset.Position(lit.Pos()).Filename, "_test.go") {
			return false
		}

		// the provider's own settings are never kept in state, and a data source cannot have a write-only property
		if tf.IsSchemaHelperType(pass, lit, "Provider") || tf.InDataSourceFile(pass, lit) {
			return false
		}

		if _, isMap := types.Unalias(pass.TypesInfo.TypeOf(lit)).Underlying().(*types.Map); !isMap {
			return true
		}

		names := map[string]bool{}
		var sensitive []*ast.KeyValueExpr
		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			name := pass.TypesInfo.Types[kv.Key].Value
			if name == nil || name.Kind() != constant.String {
				continue
			}
			names[constant.StringVal(name)] = true

			value := kv.Value
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			// a plugin sdk property or a framework resource's attribute; the framework's other schemas are never kept in state
			written, isWritten := value.(*ast.CompositeLit)
			if !isWritten {
				continue
			}

			t := pass.TypesInfo.TypeOf(written)
			if ptr, isPtr := types.Unalias(t).(*types.Pointer); isPtr {
				t = ptr.Elem()
			}

			named, isNamed := types.Unalias(t).(*types.Named)
			if !isNamed || named.Obj().Pkg() == nil {
				continue
			}

			path := named.Obj().Pkg().Path()
			if !strings.Contains(path, "/terraform-plugin-") || (!strings.HasSuffix(path, "/helper/schema") && !strings.HasSuffix(path, "/resource/schema")) {
				continue
			}

			fields := map[string]ast.Expr{}
			for _, field := range written.Elts {
				if pair, isField := field.(*ast.KeyValueExpr); isField {
					if key, isIdent := pair.Key.(*ast.Ident); isIdent {
						fields[key.Name] = pair.Value
					}
				}
			}

			// one on its way out needs no stand-in, and a block, whose Elem holds its properties, cannot be write-only
			set := astx.IsTrueConstant(pass, fields["Required"]) || astx.IsTrueConstant(pass, fields["Optional"])
			gone := fields["Deprecated"] != nil || fields["DeprecationMessage"] != nil
			if !astx.IsTrueConstant(pass, fields["Sensitive"]) || astx.IsTrueConstant(pass, fields["WriteOnly"]) || !set || gone {
				continue
			}

			if elem := pass.TypesInfo.TypeOf(fields["Elem"]); elem != nil {
				if ptr, isPtr := types.Unalias(elem).(*types.Pointer); isPtr {
					elem = ptr.Elem()
				}
				if of, isNamed := types.Unalias(elem).(*types.Named); isNamed && of.Obj().Name() == "Resource" {
					continue
				}
			}

			sensitive = append(sensitive, kv)
		}

		for _, kv := range sensitive {
			name := constant.StringVal(pass.TypesInfo.Types[kv.Key].Value)
			if !names[name+"_wo"] {
				pass.Reportf(kv.Key.Pos(), "sensitive property %q is kept in state - add a write-only %q beside it", name, name+"_wo")
			}
		}

		return true
	})

	return nil, nil
}
