// Package AZT016 defines an analyzer that reports a region written out in a test's Terraform.
package AZT016

import (
	"go/constant"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a location in a test's Terraform is filled in from the regions the tests are set to run in, not written out there or in
// the Go that fills it. A test with its own region ignores that setting, so it fails wherever that region is out of quota or not allowed.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT016",
	Doc:      "check that a test's Terraform does not write out a region",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT016_test_location_written_out/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT016")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		_ = hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
			attr, ok := n.(*hclsyntax.Attribute)
			if !ok || attr.Name != "location" {
				return nil
			}

			// written out in the Terraform. global is not a region: it is where resources that live in none are put
			if value, ok := c.String(attr.Expr); ok {
				if value != "" && !strings.EqualFold(value, "global") {
					pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "location %q is written out: fill it in from the regions the tests are set to run in, such as data.Locations.Primary", value)
				}

				return nil
			}

			// filled in whole by one Go value, as in "%s" or %q, and that value is written out in the Go
			at := attr.Expr.Range()
			for _, v := range c.Verbs {
				whole := (v.Start == at.Start.Byte && v.End == at.End.Byte) || (v.Start == at.Start.Byte+1 && v.End == at.End.Byte-1)
				if !whole || v.Arg == nil {
					continue
				}

				known := pass.TypesInfo.Types[v.Arg].Value
				if known == nil || known.Kind() != constant.String {
					continue
				}

				if value := constant.StringVal(known); value != "" && !strings.EqualFold(value, "global") {
					pass.Reportf(v.Arg.Pos(), "location is filled in with %q, which is written out: fill it in from the regions the tests are set to run in, such as data.Locations.Primary", value)
				}
			}

			return nil
		})
	}

	return nil, nil
}
