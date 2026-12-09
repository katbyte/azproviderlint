// Package AZT034 defines an analyzer that reports a test reading the tenant or subscription ID from the environment.
package AZT034

import (
	"go/ast"
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/astx"
)

// Analyzer checks that a test does not read ARM_TENANT_ID or ARM_SUBSCRIPTION_ID from the environment. Terraform already knows both, so a
// test that reads them itself is tied to how the tests happen to be set up, and fails where they are signed in another way.
var Analyzer = &analysis.Analyzer{
	Name: "AZT034",
	Doc:  "check that tests do not read the tenant or subscription ID from the environment",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT034_tenant_subscription_from_environment/README.md",
	Run:  run,
}

// the variable, and where its value is better taken from
var variables = map[string]string{
	"ARM_TENANT_ID":       "reads the tenant from the environment: take it from data.azurerm_client_config in the test's Terraform",
	"ARM_SUBSCRIPTION_ID": "reads the subscription from the environment: take it from data.azurerm_client_config in the test's Terraform, or data.Subscriptions.Primary in the Go",
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		// the provider and the test helpers have to read these, and neither is a test file
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}

			fn := astx.CalledFunc(pass, call)
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "os" || (fn.Name() != "Getenv" && fn.Name() != "LookupEnv") {
				return true
			}

			// the name, typed out or held in a constant
			name := pass.TypesInfo.Types[call.Args[0]].Value
			if name == nil || name.Kind() != constant.String {
				return true
			}

			if instead, ok := variables[constant.StringVal(name)]; ok {
				pass.Reportf(call.Pos(), "os.%s(%q) %s", fn.Name(), constant.StringVal(name), instead)
			}

			return true
		})
	}

	return nil, nil
}
