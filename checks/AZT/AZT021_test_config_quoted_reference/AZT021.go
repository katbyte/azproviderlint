// Package AZT021 defines an analyzer that reports a reference written in quotes in a test's Terraform.
package AZT021

import (
	"regexp"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that depends_on, provider, ignore_changes and replace_triggered_by in a test's Terraform name what they mean without
// quotes. In quotes is how they were written before Terraform 0.12, and it has warned about them since.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT021",
	Doc:      "check that a test's Terraform does not write a reference in quotes",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT021_test_config_quoted_reference/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// what can be written as it is once the quotes are gone: a name, with the properties and indexes that follow it
var reference = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+|\[\d+\])*$`)

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT021")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// a reference on its own, or each one of a list
		check := func(attr *hclsyntax.Attribute) {
			values := []hclsyntax.Expression{attr.Expr}
			if list, ok := attr.Expr.(*hclsyntax.TupleConsExpr); ok {
				values = list.Exprs
			}

			for _, value := range values {
				name, ok := c.String(value)
				if !ok || name == "" {
					continue
				}

				d := analysis.Diagnostic{
					Pos:     c.Pos(value.Range().Start.Byte),
					End:     c.Pos(value.Range().End.Byte),
					Message: attr.Name + " names " + c.Text(value.Range()) + " in quotes: write " + name,
				}

				if edit, ok := c.Edit(value.Range(), name); ok && reference.MatchString(name) {
					d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Take the reference out of the quotes", TextEdits: []analysis.TextEdit{edit}}}
				}

				pass.Report(d)
			}
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" && block.Type != "data" && block.Type != "module" && block.Type != "output" {
				continue
			}

			for _, name := range []string{"depends_on", "provider"} {
				if attr, ok := block.Body.Attributes[name]; ok {
					check(attr)
				}
			}

			for _, inner := range block.Body.Blocks {
				if inner.Type != "lifecycle" {
					continue
				}

				for _, name := range []string{"ignore_changes", "replace_triggered_by"} {
					if attr, ok := inner.Body.Attributes[name]; ok {
						check(attr)
					}
				}
			}
		}
	}

	return nil, nil
}
