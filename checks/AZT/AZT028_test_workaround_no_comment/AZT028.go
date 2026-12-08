// Package AZT028 defines an analyzer that reports a workaround in a test's Terraform with no comment saying why it is there.
package AZT028

import (
	"bytes"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a workaround in a test's Terraform has a comment beside it: a sleep, a shell command, ignore_changes, or letting a
// resource group be deleted with things still in it. Each hides something the service or the provider gets wrong, and without the reason
// nobody can tell when it is safe to take out.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT028",
	Doc:      "check that a workaround in a test's Terraform has a comment saying why it is there",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT028_test_workaround_no_comment/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT028")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// a placeholder alone on its line is read as a comment, and is not one
		filled := map[int]bool{}
		for _, v := range c.Verbs {
			filled[v.Start] = v.Line
		}

		// the lines with a comment on them, and the ones with nothing but a comment. comments are not part of what parsing returns, so
		// the text is read again as tokens
		beside, alone := map[int]bool{}, map[int]bool{}
		tokens, _ := hclsyntax.LexConfig(c.Src, "", hcl.InitialPos)
		for _, tok := range tokens {
			if tok.Type != hclsyntax.TokenComment || filled[tok.Range.Start.Byte] {
				continue
			}

			// a comment that runs to the end of its line takes the line break with it
			last := tok.Range.End.Line
			if bytes.HasSuffix(tok.Bytes, []byte("\n")) {
				last--
			}

			before := c.Src[:tok.Range.Start.Byte]
			own := strings.TrimSpace(string(before[bytes.LastIndexByte(before, '\n')+1:])) == ""
			for line := tok.Range.Start.Line; line <= last; line++ {
				beside[line] = true
				alone[line] = own
			}
		}

		// a comment on the same line, or alone on the line above
		check := func(what string, at ...hcl.Range) {
			for _, r := range at {
				if beside[r.Start.Line] || alone[r.Start.Line-1] {
					return
				}
			}

			pass.Reportf(c.Pos(at[0].Start.Byte), "%s has no comment saying why it is needed: add one on the line above, so the next reader knows when it can go", what)
		}

		for block := range c.Blocks() {
			switch {
			case block.Type == "resource" && len(block.Labels) == 2 && block.Labels[0] == "time_sleep":
				check("time_sleep", block.TypeRange)
			case block.Type == "provisioner" && len(block.Labels) == 1:
				check(`provisioner "`+block.Labels[0]+`"`, block.TypeRange)
			}

			// a comment above the lifecycle block counts for what is in it
			if attr, ok := block.Body.Attributes["ignore_changes"]; ok && block.Type == "lifecycle" {
				check("ignore_changes", attr.NameRange, block.TypeRange)
			}

			if attr, ok := block.Body.Attributes["prevent_deletion_if_contains_resources"]; ok {
				if lit, ok := attr.Expr.(*hclsyntax.LiteralValueExpr); ok && lit.Val.RawEquals(cty.False) {
					check("prevent_deletion_if_contains_resources = false", attr.NameRange)
				}
			}
		}
	}

	return nil, nil
}
