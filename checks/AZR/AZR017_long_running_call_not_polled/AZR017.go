// Package AZR017 defines an analyzer that reports a long-running SDK call made without its ThenPoll form.
package AZR017

import (
	"go/ast"
	"go/types"
	"slices"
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

// otherWaits are the waits a provider writes itself: on a poller, and on a state change.
var otherWaits = []string{"PollUntilDone", "WaitForState", "WaitForStateContext"}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	insp.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if !push || !isCall || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}

		method, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !isMethod {
			return true
		}

		// the SDK gives an operation that takes time two methods, the second named for the first: Delete and DeleteThenPoll
		selected := pass.TypesInfo.Selections[method]
		if selected == nil || selected.Kind() != types.MethodVal || strings.HasSuffix(method.Sel.Name, waits) {
			return true
		}

		polled, _, _ := types.LookupFieldOrMethod(selected.Recv(), true, selected.Obj().Pkg(), method.Sel.Name+waits)
		if _, isFunc := polled.(*types.Func); !isFunc {
			return true
		}

		var body *ast.BlockStmt
		for i := len(stack) - 1; i >= 0 && body == nil; i-- {
			switch fn := stack[i].(type) {
			case *ast.FuncDecl:
				body = fn.Body

			case *ast.FuncLit:
				body = fn.Body
			}
		}

		// the response, when it is kept in a variable
		var kept types.Object
		if assign, isAssign := stack[len(stack)-2].(*ast.AssignStmt); isAssign && len(assign.Rhs) == 1 && len(assign.Lhs) > 1 {
			if response, isName := assign.Lhs[0].(*ast.Ident); isName && response.Name != "_" {
				kept = pass.TypesInfo.ObjectOf(response)
			}
		}

		// Two calls are left alone. One whose response is used for more than waiting on it, as the form that waits gives back only an error.
		// And one followed by a wait on something else, a poller of the provider's own or a state change, written where the SDK's wait will not do.
		if body != nil {
			// polled holds the mentions that only wait on a response; over is where the variable is next given something else
			polled, excused, over := map[*ast.Ident]bool{}, false, body.End()
			ast.Inspect(body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					for _, to := range n.Lhs {
						if name, isName := to.(*ast.Ident); isName && n.Pos() > call.End() && kept != nil && pass.TypesInfo.ObjectOf(name) == kept {
							over = min(over, n.Pos())
						}
					}

				case *ast.SelectorExpr:
					if of, isName := n.X.(*ast.Ident); isName && n.Sel.Name == "Poller" {
						polled[of] = true
					}

					if from, isField := n.X.(*ast.SelectorExpr); n.Pos() > call.End() && slices.Contains(otherWaits, n.Sel.Name) {
						excused = excused || !isField || from.Sel.Name != "Poller"
					}

				case *ast.Ident:
					excused = excused || (kept != nil && pass.TypesInfo.Uses[n] == kept && !polled[n] && n.Pos() > call.End() && n.Pos() < over)
				}

				return !excused
			})

			if excused {
				return true
			}
		}

		pass.Reportf(method.Sel.Pos(), "%s returns before the operation is done - use %s, which waits for it", method.Sel.Name, method.Sel.Name+waits)

		return true
	})

	return nil, nil
}
