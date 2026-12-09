// Package AZT024 defines an analyzer that reports an expiry date written out in a test's Terraform.
package AZT024

import (
	"regexp"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that the date something ends or expires on is not written out in a test's Terraform. A written-out date passes one day, and
// from then on the test fails for a reason that has nothing to do with the resource.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT024",
	Doc:      "check that a test's Terraform does not write out an expiry date",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT024_test_expiry_date_written_out/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// a property that says when something ends: expiry, expiration_date, expires_on, end, end_date, end_time, not_after
var ends = regexp.MustCompile(`expir|^end$|^end_(date|time)|^not_after`)

// a date, with or without a time after it
var date = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ].*)?$`)

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT024")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			attr, ok := n.(*hclsyntax.Attribute)
			if !ok || !ends.MatchString(attr.Name) {
				return nil
			}

			if value, ok := c.String(attr.Expr); ok && date.MatchString(value) {
				pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "%s is a date written out, %q, and the test fails once it has passed: work it out from today in the Go and fill it in", attr.Name, value)
			}

			return nil
		})
	}

	return nil, nil
}
