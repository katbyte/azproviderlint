// Package AZT030 defines an analyzer that reports test config functions that call each other for ever.
package AZT030

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/astx"
)

// Analyzer checks that the functions a test builds its Terraform with do not call each other in a loop. Go compiles it, and nothing notices
// until a test that uses one of them is run and crashes.
var Analyzer = &analysis.Analyzer{
	Name: "AZT030",
	Doc:  "check that test config functions do not call each other for ever",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT030_test_config_call_loop/README.md",
	Run:  run,
}

// one function calling another
type call struct {
	to *types.Func
	at token.Pos
}

func run(pass *analysis.Pass) (any, error) {
	// the functions that return a string and have nothing that decides whether a call is made, so every call in them happens every time
	var order []*types.Func
	calls := map[*types.Func][]call{}
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}

			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}

			results := fn.Signature().Results()
			if results.Len() != 1 || !types.Identical(results.At(0).Type(), types.Typ[types.String]) {
				continue
			}

			var made []call
			decides := false
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.BranchStmt:
					decides = true
				case *ast.BinaryExpr:
					decides = decides || n.Op == token.LAND || n.Op == token.LOR
				case *ast.CallExpr:
					if to := astx.CalledFunc(pass, n); to != nil && to.Pkg() == pass.Pkg {
						made = append(made, call{to: to.Origin(), at: n.Pos()})
					}
				}

				return !decides
			})
			if decides {
				continue
			}

			order = append(order, fn)
			calls[fn] = made
		}
	}

	// the calls that lead from one function back to another, the first of them first. A function that calls itself is not followed:
	// staticcheck reports that one.
	var back func(from, to *types.Func, seen map[*types.Func]bool) []call
	back = func(from, to *types.Func, seen map[*types.Func]bool) []call {
		seen[from] = true
		for _, c := range calls[from] {
			if c.to == to && from != to {
				return []call{c}
			}

			if _, straight := calls[c.to]; !straight || seen[c.to] {
				continue
			}

			if rest := back(c.to, to, seen); rest != nil {
				return append([]call{c}, rest...)
			}
		}

		return nil
	}

	// one report for each loop, in the function that comes first
	reported := map[*types.Func]bool{}
	for _, fn := range order {
		if reported[fn] {
			continue
		}

		loop := back(fn, fn, map[*types.Func]bool{})
		if loop == nil {
			continue
		}

		reported[fn] = true
		for _, c := range loop {
			reported[c.to] = true
		}

		pass.Reportf(loop[0].at, "%s calls %s, which leads back to %[1]s, for ever: any test that uses it crashes when it is run", fn.Name(), loop[0].to.Name())
	}

	return nil, nil
}
