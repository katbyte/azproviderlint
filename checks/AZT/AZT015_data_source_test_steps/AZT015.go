// Package AZT015 defines an analyzer that reports a data source's test that checks no values, or that has an import step.
package AZT015

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the steps of a data source's test: reading values is all a data source does, so a step that checks none proves nothing, and
// there is nothing of a data source to import.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT015",
	Doc:      "check that a data source's test checks values and has no import step",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT015_data_source_test_steps/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// valueless are the calls a check can be made of that look at no value: the ones that put checks together, name what is checked, and ask Azure
// whether it is there.
var valueless = []string{"ComposeTestCheckFunc", "ComposeAggregateTestCheckFunc", "That", "ExistsInAzure"}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call, isCall := n.(*ast.CallExpr)
		if !isCall {
			return
		}

		// a data source's test is run by one of the DataSourceTest functions, which is handed its steps written out
		if fn := astx.CalledFunc(pass, call); fn == nil || !strings.HasPrefix(fn.Name(), "DataSourceTest") {
			return
		}

		for _, arg := range call.Args {
			steps, isList := arg.(*ast.CompositeLit)
			if !isList {
				continue
			}

			for _, step := range steps.Elts {
				if made, isCall := step.(*ast.CallExpr); isCall {
					if fn := astx.CalledFunc(pass, made); fn != nil && fn.Name() == "ImportStep" {
						pass.Report(analysis.Diagnostic{Pos: made.Pos(), End: made.End(), Message: "a data source has nothing to import - remove the import step", SuggestedFixes: []analysis.SuggestedFix{{Message: "Remove the import step", TextEdits: []analysis.TextEdit{astx.DeleteLine(pass, made)}}}})
					}

					continue
				}

				written, isWritten := step.(*ast.CompositeLit)
				if !isWritten {
					continue
				}

				fields := map[string]ast.Expr{}
				for _, elt := range written.Elts {
					if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
						if field, isName := kv.Key.(*ast.Ident); isName {
							fields[field.Name] = kv.Value
						}
					}
				}

				// a step that is meant to fail, or only plans, has no values to check
				if astx.IsTrueConstant(pass, fields["ImportState"]) {
					pass.Reportf(written.Pos(), "a data source has nothing to import - remove the import step")

					continue
				}
				if fields["Config"] == nil || fields["ExpectError"] != nil || astx.IsTrueConstant(pass, fields["PlanOnly"]) {
					continue
				}

				// a check made of anything this cannot read is taken to look at a value
				looks := false
				if fields["Check"] != nil {
					ast.Inspect(fields["Check"], func(n ast.Node) bool {
						if inner, isCall := n.(*ast.CallExpr); isCall {
							fn := astx.CalledFunc(pass, inner)
							looks = looks || fn == nil || !slices.Contains(valueless, fn.Name())
						}

						return !looks
					})
				}

				if !looks {
					pass.Reportf(written.Pos(), "this step of a data source's test checks no values - check what it reads, with check.That(data.ResourceName).Key(...)")
				}
			}
		}
	})

	return nil, nil
}
