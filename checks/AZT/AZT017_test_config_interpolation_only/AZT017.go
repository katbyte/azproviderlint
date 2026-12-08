// Package AZT017 defines an analyzer that reports a value in a test's Terraform that is one expression wrapped in quotes.
package AZT017

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test's Terraform does not write "${x}" where x would do. The quotes and braces are how Terraform was written before
// 0.12, and it has warned about them since.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT017",
	Doc:      "check that a test's Terraform does not wrap a lone expression in quotes",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT017_test_config_interpolation_only/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT017")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// the key of a map is the one place the quotes matter: without them it is a name, not something worked out
		keys := map[hclsyntax.Node]bool{}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			if key, ok := n.(*hclsyntax.ObjectConsKeyExpr); ok {
				keys[key.Wrapped] = true
			}

			wrap, ok := n.(*hclsyntax.TemplateWrapExpr)
			if !ok || keys[wrap] {
				return nil
			}

			inner := c.Text(wrap.Wrapped.Range())
			d := analysis.Diagnostic{
				Pos:     c.Pos(wrap.Range().Start.Byte),
				End:     c.Pos(wrap.Range().End.Byte),
				Message: c.Text(wrap.Range()) + " is one expression in quotes: write " + inner,
			}

			if edit, ok := c.Edit(wrap.Range(), inner); ok {
				d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Take the expression out of the quotes", TextEdits: []analysis.TextEdit{edit}}}
			}

			pass.Report(d)

			return nil
		})
	}

	return nil, nil
}
