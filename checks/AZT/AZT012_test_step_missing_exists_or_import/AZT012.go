// Package AZT012 defines an analyzer that reports an acceptance test step that does not check what it made or read: a resource's must check the
// resource exists and be followed by an import step, a data source's must check a value and has nothing to import.
package AZT012

import (
	"fmt"
	"go/ast"
	"go/constant"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks every step of an acceptance test that applies a config. Applying a config proves only that Terraform did not fail: for a
// resource the exists check proves it was made, and the import step after it proves what was saved matches what the API gives back. A data source
// only reads, so its step must check a value, and it has nothing to import.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT012",
	Doc:      "check that each step of a resource's acceptance test checks the resource exists and is followed by an import step, and each step of a data source's checks a value and is not",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT012_test_step_missing_exists_or_import/README.md",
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

	// called gives the name of the function a call runs, or nothing when it is not a call
	called := func(e ast.Expr) string {
		call, isCall := e.(*ast.CallExpr)
		if !isCall {
			return ""
		}

		if fn := astx.CalledFunc(pass, call); fn != nil {
			return fn.Name()
		}

		return ""
	}

	// fields gives the fields a step written out in place sets, by name
	fields := func(e ast.Expr) map[string]ast.Expr {
		lit, isLit := e.(*ast.CompositeLit)
		if !isLit {
			return nil
		}

		set := map[string]ast.Expr{}
		for _, elt := range lit.Elts {
			if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
				if key, isField := kv.Key.(*ast.Ident); isField {
					set[key.Name] = kv.Value
				}
			}
		}

		return set
	}

	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl, isDecl := n.(*ast.FuncDecl)
		if !isDecl || decl.Body == nil {
			return
		}

		// the calls that run a test, and whether the test's data is built for a data source
		var runs []*ast.CallExpr
		builtForData := false
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			call, isCall := n.(*ast.CallExpr)
			if !isCall || len(call.Args) == 0 {
				return true
			}

			fn := astx.CalledFunc(pass, call)
			if fn == nil {
				return true
			}

			if of, isText := pass.TypesInfo.Types[call.Args[min(1, len(call.Args)-1)]]; fn.Name() == "BuildTestData" && isText && of.Value != nil && of.Value.Kind() == constant.String {
				builtForData = builtForData || strings.HasPrefix(constant.StringVal(of.Value), "data.")
			}

			if fn.Signature().Recv() != nil && (strings.HasPrefix(fn.Name(), "DataSourceTest") || (strings.HasPrefix(fn.Name(), "Resource") && strings.Contains(fn.Name(), "Test"))) {
				runs = append(runs, call)
			}

			return true
		})

		for _, runner := range runs {
			// only steps written out where the test is run can be read
			steps, isList := runner.Args[len(runner.Args)-1].(*ast.CompositeLit)
			if !isList {
				continue
			}

			// which of the two a test is for is settled here, once: a data source's is run by a DataSourceTest function, or has its data built
			// for one
			dataSource := builtForData || strings.HasPrefix(called(runner), "DataSourceTest")

			// a resource's test is a TestAcc function; one with DataSource in its name and nothing else to say so could be either, and is left
			// alone
			if !dataSource && (decl.Recv != nil || !strings.HasPrefix(decl.Name.Name, "TestAcc") || strings.Contains(decl.Name.Name, "DataSource")) {
				continue
			}

			for i, step := range steps.Elts {
				set := fields(step)

				// a data source has nothing to import; a step a helper makes is one line to take out, one written out is left for a person
				if dataSource && (strings.HasPrefix(called(step), "Import") || astx.IsTrueConstant(pass, set["ImportState"])) {
					report := analysis.Diagnostic{Pos: step.Pos(), End: step.End(), Message: fmt.Sprintf("step %d of %s is an import step, and a data source has nothing to import - remove it", i+1, decl.Name.Name)}
					if set == nil {
						report.SuggestedFixes = []analysis.SuggestedFix{{Message: "Remove the import step", TextEdits: []analysis.TextEdit{astx.DeleteLine(pass, step)}}}
					}

					pass.Report(report)

					continue
				}

				// a step that applies a config: one written out with a config, or ApplyStep, which also checks the resource exists
				applies := called(step) == "ApplyStep"
				if set != nil {
					applies = set["Config"] != nil && set["ExpectError"] == nil && !astx.IsTrueConstant(pass, set["PlanOnly"]) && !astx.IsTrueConstant(pass, set["Destroy"]) && !astx.IsTrueConstant(pass, set["ImportState"])
				}
				if !applies {
					continue
				}

				// a data source's step must look at a value: a check made of anything that cannot be read here is taken to, and so is a step a
				// helper makes
				if dataSource {
					looks := set == nil
					if set["Check"] != nil {
						ast.Inspect(set["Check"], func(n ast.Node) bool {
							if inner, isCall := n.(*ast.CallExpr); isCall {
								fn := astx.CalledFunc(pass, inner)
								looks = looks || fn == nil || !slices.Contains(valueless, fn.Name())
							}

							return !looks
						})
					}

					if !looks {
						pass.Reportf(step.Pos(), "step %d of %s checks no values - check what the data source reads, with check.That(data.ResourceName).Key(...)", i+1, decl.Name.Name)
					}

					continue
				}

				// a step that checks the resource is gone has nothing to exist or import
				exists, gone := called(step) == "ApplyStep", false
				ast.Inspect(step, func(n ast.Node) bool {
					if call, isCall := n.(*ast.CallExpr); isCall {
						gone, exists = gone || strings.Contains(called(call), "NotExist"), exists || (strings.Contains(called(call), "Exists") && !strings.Contains(called(call), "NotExist"))
					}

					return true
				})
				if gone {
					continue
				}

				// what follows imports the resource, or tries to create it again to show the provider refuses to
				var next ast.Expr
				if i+1 < len(steps.Elts) {
					next = steps.Elts[i+1]
				}
				after := fields(next)
				imports := next != nil && (strings.HasPrefix(called(next), "Import") || called(next) == "RequiresImportErrorStep" || astx.IsTrueConstant(pass, after["ImportState"]) || called(after["ExpectError"]) == "RequiresImportError")

				if !exists {
					pass.Reportf(step.Pos(), "step %d of %s never checks the resource exists - add check.That(data.ResourceName).ExistsInAzure(r) to its Check", i+1, decl.Name.Name)
				}
				if !imports {
					pass.Reportf(step.Pos(), "step %d of %s is not followed by an import step - add data.ImportStep() after it", i+1, decl.Name.Name)
				}
			}
		}
	})

	return nil, nil
}
