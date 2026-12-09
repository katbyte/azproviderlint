// Package AZT023 defines an analyzer that reports a resource group in a test's Terraform whose name has no random part.
package AZT023

import (
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that the name of every resource group a test makes has a part filled in at run time. With a fixed name, two runs of the
// test at once make the same group, and one left behind by a failed run stops the next.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT023",
	Doc:      "check that resource groups in a test's Terraform have a random part in their name",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT023_resource_group_name_not_random/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT023")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[0] != "azurerm_resource_group" {
				continue
			}

			attr, ok := block.Body.Attributes["name"]
			if !ok {
				continue
			}

			// a plain string is the whole name: nothing in it is filled in or worked out
			if name, ok := c.String(attr.Expr); ok && name != "" {
				pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "resource group name %q has no random part, so two runs of the test at once make the same group", name)
			}
		}
	}

	return nil, nil
}
