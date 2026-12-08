// Package AZT025 defines an analyzer that reports an email address in a test's Terraform at a domain someone owns.
package AZT025

import (
	"regexp"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that an email address in a test's Terraform is at example.com, example.org or example.net, the domains kept for examples.
// Any other domain belongs to someone, and a test that makes a real resource can send them mail.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT025",
	Doc:      "check that email addresses in a test's Terraform are at a domain kept for examples",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT025_test_email_domain/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// a string that is an email address and nothing else. the part before the @ may be filled in at run time, the domain may not
var email = regexp.MustCompile(`^"[^"@\s$]+@([A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+)"$`)

// the domains and endings kept for examples and tests, which nobody can own
var reserved = regexp.MustCompile(`(^|\.)(example\.(com|org|net)|example|test|invalid|localhost)$`)

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT025")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			tmpl, ok := n.(*hclsyntax.TemplateExpr)
			if !ok {
				return nil
			}

			text := c.Text(tmpl.Range())
			m := email.FindStringSubmatchIndex(text)
			if len(m) < 4 || reserved.MatchString(strings.ToLower(text[m[2]:m[3]])) {
				return nil
			}

			domain := hcl.Range{Start: hcl.Pos{Byte: tmpl.Range().Start.Byte + m[2]}, End: hcl.Pos{Byte: tmpl.Range().Start.Byte + m[3]}}
			d := analysis.Diagnostic{
				Pos:     c.Pos(domain.Start.Byte),
				End:     c.Pos(domain.End.Byte),
				Message: text + " is an address at a domain someone owns: use example.com, which is kept for examples",
			}

			if edit, ok := c.Edit(domain, "example.com"); ok {
				d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Use example.com", TextEdits: []analysis.TextEdit{edit}}}
			}

			pass.Report(d)

			return nil
		})
	}

	return nil, nil
}
