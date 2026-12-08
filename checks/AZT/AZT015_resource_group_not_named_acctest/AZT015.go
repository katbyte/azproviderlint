// Package AZT015 defines an analyzer that reports a resource group in a test's Terraform that is not named acctest.
package AZT015

import (
	"strings"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that every resource group a test makes has a name starting with acctest. What a failed test leaves behind is cleaned up by
// that name, so a group named anything else stays in the subscription until someone finds it.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT015",
	Doc:      "check that resource groups in a test's Terraform are named acctest",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT015_resource_group_not_named_acctest/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

const prefix = "acctest"

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT015")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[0] != "azurerm_resource_group" {
				continue
			}

			// a name worked out somewhere else says nothing here
			attr, ok := block.Body.Attributes["name"]
			if !ok {
				continue
			}
			if _, ok := attr.Expr.(*hclsyntax.TemplateExpr); !ok {
				continue
			}

			// what the name starts with, up to the first part filled in at run time
			text := c.Text(attr.Expr.Range())
			start := strings.ToLower(strings.TrimPrefix(text, `"`))
			if i := strings.IndexAny(start, `%$"`); i >= 0 {
				start = start[:i]
			}

			// too short to tell: the rest of the word may be filled in
			if strings.HasPrefix(start, prefix) || strings.HasPrefix(prefix, start) {
				continue
			}

			pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "resource group name %s does not start with acctest, so the clean-up of what tests leave behind will not find it", text)
		}
	}

	return nil, nil
}
