// Package AZT031 defines an analyzer that reports a key vault in a test's Terraform with purge protection on and a long retention.
package AZT031

import (
	"math/big"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a key vault a test makes with purge protection on keeps what is deleted for 7 days, the shortest allowed. A protected
// vault cannot be cleared out early, so with the default it holds its name, and a place in the quota, for 90 days after the test is done.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT031",
	Doc:      "check that a key vault in a test with purge protection on has the shortest retention",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT031_purge_protection_long_retention/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// the resources that keep what is deleted for 90 days unless told otherwise, and for 7 at the least
var kinds = map[string]bool{
	"azurerm_key_vault": true,
	"azurerm_key_vault_managed_hardware_security_module": true,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT031")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 || !kinds[block.Labels[0]] {
				continue
			}

			purge, ok := block.Body.Attributes["purge_protection_enabled"]
			if !ok {
				continue
			}

			on, ok := purge.Expr.(*hclsyntax.LiteralValueExpr)
			if !ok || !on.Val.RawEquals(cty.True) {
				continue
			}

			days, ok := block.Body.Attributes["soft_delete_retention_days"]
			if !ok {
				pass.Reportf(c.Pos(purge.NameRange.Start.Byte), "purge_protection_enabled is on and soft_delete_retention_days is not set, so what the test leaves behind stays for 90 days: set it to 7, the shortest")
				continue
			}

			// a number written out. One that is filled in or worked out is left alone
			count, ok := days.Expr.(*hclsyntax.LiteralValueExpr)
			if !ok || count.Val.IsNull() || count.Val.Type() != cty.Number || count.Val.AsBigFloat().Cmp(big.NewFloat(7)) <= 0 {
				continue
			}

			at := days.Expr.Range()
			d := analysis.Diagnostic{
				Pos:     c.Pos(at.Start.Byte),
				End:     c.Pos(at.End.Byte),
				Message: "soft_delete_retention_days is " + c.Text(at) + " with purge protection on, so what the test leaves behind stays that long: set it to 7, the shortest",
			}

			if edit, ok := c.Edit(at, "7"); ok {
				d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Set it to 7", TextEdits: []analysis.TextEdit{edit}}}
			}

			pass.Report(d)
		}
	}

	return nil, nil
}
