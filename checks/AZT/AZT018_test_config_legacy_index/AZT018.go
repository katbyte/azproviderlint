// Package AZT018 defines an analyzer that reports an index written with a dot in a test's Terraform.
package AZT018

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test's Terraform writes list[0].id, not list.0.id. The dot is how an index was written before Terraform 0.12, and
// reads as a property named 0.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT018",
	Doc:      "check that a test's Terraform does not write an index with a dot",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT018_test_config_legacy_index/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT018")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			var steps hcl.Traversal
			switch e := n.(type) {
			case *hclsyntax.ScopeTraversalExpr:
				steps = e.Traversal
			case *hclsyntax.RelativeTraversalExpr:
				steps = e.Traversal
			default:
				return nil
			}

			for _, step := range steps {
				index, ok := step.(hcl.TraverseIndex)
				if !ok {
					continue
				}

				text := c.Text(index.SrcRange)
				if !strings.HasPrefix(text, ".") {
					continue
				}

				want := "[" + text[1:] + "]"
				d := analysis.Diagnostic{
					Pos:     c.Pos(index.SrcRange.Start.Byte),
					End:     c.Pos(index.SrcRange.End.Byte),
					Message: text + " is an index written with a dot: write " + want,
				}

				if edit, ok := c.Edit(index.SrcRange, want); ok {
					d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Write the index in brackets", TextEdits: []analysis.TextEdit{edit}}}
				}

				pass.Report(d)
			}

			return nil
		})
	}

	return nil, nil
}
