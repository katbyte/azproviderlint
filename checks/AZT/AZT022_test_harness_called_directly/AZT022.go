// Package AZT022 defines an analyzer that reports a test that runs Terraform's test harness itself.
package AZT022

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/astx"
)

// Analyzer checks that a test does not call resource.Test or resource.ParallelTest itself. The helpers in the provider's internal/acceptance
// package call them for it, and add what every test needs on the way: the provider, the checks that nothing is left behind, and anything
// that looks at each step. A test that goes around them gets none of that. A test with a query step is left alone: the helpers cannot run
// one yet.
var Analyzer = &analysis.Analyzer{
	Name: "AZT022",
	Doc:  "check that tests run through internal/acceptance, not the test harness itself",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT022_test_harness_called_directly/README.md",
	Run:  run,
}

// The Terraform test harnesses.
var harnessPackages = map[string]bool{
	"github.com/hashicorp/terraform-plugin-testing/helper/resource": true,
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource":  true,
}

func run(pass *analysis.Pass) (any, error) {
	// the helpers themselves, and their own tests, are where the harness is meant to be called
	if strings.Contains(pass.Pkg.Path()+"/", "/internal/acceptance/") {
		return nil, nil
	}

	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			fn := astx.CalledFunc(pass, call)
			if fn == nil || fn.Pkg() == nil || !harnessPackages[fn.Pkg().Path()] || (fn.Name() != "Test" && fn.Name() != "ParallelTest") {
				return true
			}

			// a list resource's test has a step that queries, which the helpers have no way to run yet
			queries := false
			ast.Inspect(call, func(n ast.Node) bool {
				if kv, ok := n.(*ast.KeyValueExpr); ok {
					if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Query" {
						queries = true
					}
				}

				return !queries
			})
			if queries {
				return true
			}

			pass.Reportf(call.Pos(), "resource.%s is called by the test itself: run it through internal/acceptance, as in data.ResourceTest, so nothing the helpers add is missed", fn.Name())

			return true
		})
	}

	return nil, nil
}
