// Package AZT026 defines an analyzer that reports a test's Terraform that mixes numbered and unnumbered placeholders.
package AZT026

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test's Terraform does not use a plain placeholder such as %d after a numbered one such as %[1]d. The plain one takes
// the value after the numbered one's, not the next unused value, which is easy to get wrong and passes silently when the types match.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT026",
	Doc:      "check that a test's Terraform does not use a plain placeholder after a numbered one",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT026_test_config_mixed_placeholders/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT026")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// one report for each string, at the first plain placeholder that follows a numbered one
		numbered := ""
		for _, v := range c.Verbs {
			// only a string that fmt fills has placeholders at all
			if v.Arg == nil {
				continue
			}

			text := c.Text(hcl.Range{Start: hcl.Pos{Byte: v.Start}, End: hcl.Pos{Byte: v.End}})
			if strings.Contains(text, "[") {
				numbered = text
				continue
			}

			if numbered != "" {
				pass.Reportf(c.Pos(v.Start), "%s after %s takes the value after that one's, not the next unused value: number every placeholder in the string, or none", text, numbered)
				break
			}
		}
	}

	return nil, nil
}
