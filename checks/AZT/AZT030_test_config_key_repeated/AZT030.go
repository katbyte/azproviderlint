// Package AZT030 defines an analyzer that reports a map in a test's Terraform that sets the same key twice.
package AZT030

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that no map in a test's Terraform sets the same key twice. Terraform takes the last one and says nothing, so the first
// value is never sent and the test is not testing what it reads as testing.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT030",
	Doc:      "check that a map in a test's Terraform does not set the same key twice",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT030_test_config_key_repeated/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT030")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			m, ok := n.(*hclsyntax.ObjectConsExpr)
			if !ok {
				return nil
			}

			seen := map[string]bool{}
			for _, item := range m.Items {
				// a key in brackets is worked out, and one with a placeholder in it is filled in at run time
				key, ok := item.KeyExpr.(*hclsyntax.ObjectConsKeyExpr)
				if !ok || key.ForceNonLiteral || c.Unknown(key.Range()) {
					continue
				}

				// env and "env" are the same key
				name := hcl.ExprAsKeyword(key.Wrapped)
				if name == "" {
					quoted, ok := c.String(key.Wrapped)
					if !ok {
						continue
					}

					name = quoted
				}

				if seen[name] {
					pass.Reportf(c.Pos(key.Range().Start.Byte), "key %q is in this map twice, and only the last one counts: take one out", name)
				}

				seen[name] = true
			}

			return nil
		})
	}

	return nil, nil
}
