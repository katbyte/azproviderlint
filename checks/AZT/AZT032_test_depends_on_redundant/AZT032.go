// Package AZT032 defines an analyzer that reports a depends_on in a test's Terraform that names something the resource already refers to.
package AZT032

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that depends_on in a test's Terraform does not name something the resource already refers to. The reference alone makes
// Terraform do the two in order, so the entry adds nothing, and it reads as though there were a hidden reason for it.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT032",
	Doc:      "check that depends_on in a test's Terraform does not name something the resource already refers to",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT032_test_depends_on_redundant/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT032")

	// the resource, data source or module a reference is to: azurerm_thing.test, data.azurerm_thing.test, module.thing
	target := func(t hcl.Traversal) string {
		parts := []string{t.RootName()}
		want := 2
		if parts[0] == "data" {
			want = 3
		}

		for _, step := range t[1:] {
			attr, ok := step.(hcl.TraverseAttr)
			if !ok || len(parts) == want {
				break
			}

			parts = append(parts, attr.Name)
		}

		if len(parts) != want {
			return ""
		}

		return strings.Join(parts, ".")
	}

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 {
				continue
			}

			deps, ok := block.Body.Attributes["depends_on"]
			if !ok {
				continue
			}

			list, ok := deps.Expr.(*hclsyntax.TupleConsExpr)
			if !ok {
				continue
			}

			// what the rest of the resource refers to
			refers := map[string]bool{}
			_ = hclsyntax.VisitAll(block.Body, func(n hclsyntax.Node) hcl.Diagnostics {
				if ref, ok := n.(*hclsyntax.ScopeTraversalExpr); ok && (ref.SrcRange.Start.Byte < deps.SrcRange.Start.Byte || ref.SrcRange.Start.Byte >= deps.SrcRange.End.Byte) {
					refers[target(ref.Traversal)] = true
				}

				return nil
			})

			for _, entry := range list.Exprs {
				ref, ok := entry.(*hclsyntax.ScopeTraversalExpr)
				if !ok {
					continue
				}

				if name := target(ref.Traversal); name != "" && refers[name] {
					pass.Reportf(c.Pos(ref.SrcRange.Start.Byte), "depends_on names %s, which this resource already refers to, so it adds nothing: take it out", name)
				}
			}
		}
	}

	return nil, nil
}
