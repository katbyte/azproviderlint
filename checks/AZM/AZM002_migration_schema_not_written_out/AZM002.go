// Package AZM002 defines an analyzer that reports a state migration's schema that is not written out in the migration.
package AZM002

import (
	"go/ast"
	"go/types"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a state migration's schema is a copy of what the schema was: one taken from a shared function, or that turns on a feature
// flag, changes when they do, and then no longer reads the old state it was written for.
var Analyzer = &analysis.Analyzer{
	Name:     "AZM002",
	Doc:      "check that a state migration's schema is written out, not built from a function or a feature flag",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZM/AZM002_migration_schema_not_written_out/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || !tf.InStateMigration(pass) {
		return nil, nil
	}

	// a schema is a property, a map of them, or a block's resource; the plugin SDK keeps all three in a package named schema
	isSchema := func(t types.Type) bool {
		if byName, isMap := types.Unalias(t).(*types.Map); isMap {
			t = byName.Elem()
		}
		if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		named, isNamed := types.Unalias(t).(*types.Named)

		return isNamed && named.Obj().Pkg() != nil && named.Obj().Pkg().Name() == "schema" && (named.Obj().Name() == "Schema" || named.Obj().Name() == "Resource")
	}

	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl, isDecl := n.(*ast.FuncDecl)
		if !isDecl || decl.Body == nil {
			return
		}

		fn, isFunc := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		if !isFunc || fn.Signature().Results().Len() != 1 || !isSchema(fn.Signature().Results().At(0).Type()) {
			return
		}

		ast.Inspect(decl.Body, func(n ast.Node) bool {
			call, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}

			// a function in the migration's own package is as fixed as the migration is
			called := astx.CalledFunc(pass, call)
			if called == nil || called.Pkg() == nil || called.Pkg() == pass.Pkg {
				return true
			}

			switch {
			case called.Pkg().Name() == "features":
				pass.Reportf(call.Pos(), "a state migration's schema must not turn on %s.%s() - write out what the schema was", called.Pkg().Name(), called.Name())

			case pass.TypesInfo.TypeOf(call) != nil && isSchema(pass.TypesInfo.TypeOf(call)):
				pass.Reportf(call.Pos(), "a state migration's schema must be written out - copy what %s.%s() gave when the migration was written", called.Pkg().Name(), called.Name())
			}

			return true
		})
	})

	return nil, nil
}
