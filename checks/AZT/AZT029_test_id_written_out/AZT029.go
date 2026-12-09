// Package AZT029 defines an analyzer that reports a tenant or subscription ID written out in a test's Terraform.
package AZT029

import (
	"regexp"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test's Terraform does not write out a tenant or subscription ID. A real one is somebody's, so the test passes only
// for them and their ID is published with the code. The all-zero ID is allowed, for where any ID will do.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT029",
	Doc:      "check that a test's Terraform does not write out a tenant or subscription ID",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT029_test_id_written_out/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

const id = `[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`

// a string that is an ID and nothing else, and the subscription a resource ID starts with
var (
	whole    = regexp.MustCompile(`^` + id + `$`)
	inPath   = regexp.MustCompile(`(?i)/subscriptions/(` + id + `)`)
	property = regexp.MustCompile(`(^|_)(tenant|subscription)_id$`)
)

// the ID that is nobody's
const zero = "00000000-0000-0000-0000-000000000000"

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT029")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			switch n := n.(type) {
			case *hclsyntax.Attribute:
				// tenant_id, subscription_id and the like, set to an ID
				m := property.FindStringSubmatch(n.Name)
				if m == nil {
					return nil
				}

				if value, ok := c.String(n.Expr); ok && whole.MatchString(value) && value != zero {
					pass.Reportf(c.Pos(n.Expr.Range().Start.Byte), "%s is a %s ID written out: take it from data.azurerm_client_config, or use the all-zero ID where any will do", n.Name, m[2])
				}

			case *hclsyntax.TemplateExpr:
				// a resource ID, which starts with the subscription it is in
				text := c.Text(n.Range())
				if m := inPath.FindStringSubmatchIndex(text); len(m) == 4 && text[m[2]:m[3]] != zero && strings.HasPrefix(text, `"`) {
					pass.Reportf(c.Pos(n.Range().Start.Byte+m[2]), "a subscription ID is written out in a resource ID: take it from data.azurerm_client_config, or use the all-zero ID where any will do")
				}
			}

			return nil
		})
	}

	return nil, nil
}
