// Package AZR017 defines an analyzer that reports a long-running SDK call made without its ThenPoll form.
package AZR017

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks calls to an SDK client for an operation that has a ThenPoll form and is called without it: the plain call returns once the API
// has accepted the request, so the provider carries on, and reports success, before the work is done.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR017",
	Doc:      "check that a long-running SDK call uses its ThenPoll form when it has one",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR017_long_running_call_not_polled/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const waits = "ThenPoll"

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call, isCall := n.(*ast.CallExpr)
		if !isCall || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return
		}

		method, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !isMethod {
			return
		}

		// the SDK gives an operation that takes time two methods, the second named for the first: Delete and DeleteThenPoll
		selected := pass.TypesInfo.Selections[method]
		if selected == nil || selected.Kind() != types.MethodVal || strings.HasSuffix(method.Sel.Name, waits) {
			return
		}

		if polled, _, _ := types.LookupFieldOrMethod(selected.Recv(), true, selected.Obj().Pkg(), method.Sel.Name+waits); polled != nil {
			if _, isFunc := polled.(*types.Func); isFunc {
				pass.Reportf(method.Sel.Pos(), "%s returns before the operation is done - use %s, which waits for it", method.Sel.Name, method.Sel.Name+waits)
			}
		}
	})

	return nil, nil
}
