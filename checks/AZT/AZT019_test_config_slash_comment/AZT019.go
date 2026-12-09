// Package AZT019 defines an analyzer that reports a comment in a test's Terraform that starts with two slashes.
package AZT019

import (
	"bytes"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a comment in a test's Terraform starts with #, not //. Both work, and # is the one Terraform's own style and formatter
// use.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT019",
	Doc:      "check that comments in a test's Terraform start with #",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT019_test_config_slash_comment/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT019")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// comments are not part of what parsing returns, so the text is read again as tokens
		tokens, _ := hclsyntax.LexConfig(c.Src, "", hcl.InitialPos)
		for _, tok := range tokens {
			if tok.Type != hclsyntax.TokenComment || !bytes.HasPrefix(tok.Bytes, []byte("//")) {
				continue
			}

			slashes := hcl.Range{Start: tok.Range.Start, End: hcl.Pos{Byte: tok.Range.Start.Byte + len("//")}}
			d := analysis.Diagnostic{
				Pos:     c.Pos(slashes.Start.Byte),
				End:     c.Pos(slashes.End.Byte),
				Message: "comment starts with //: start it with #",
			}

			if edit, ok := c.Edit(slashes, "#"); ok {
				d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Start the comment with #", TextEdits: []analysis.TextEdit{edit}}}
			}

			pass.Report(d)
		}
	}

	return nil, nil
}
