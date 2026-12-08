// Package AZT033 defines an analyzer that reports an import config that writes a value out again in place of taking it from the first resource.
package AZT033

import (
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that the resource labelled import in a test's Terraform takes its values from the resource it is a second copy of. The
// test is that making the same resource twice is refused, and a value written out again can drift until the two are no longer the same.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT033",
	Doc:      "check that an import config takes its values from the first resource",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT033_import_config_written_out/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// what Terraform itself reads, which says nothing about the resource
var meta = map[string]bool{"count": true, "depends_on": true, "for_each": true, "provider": true}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT033")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		for _, block := range c.Body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[1] != "import" {
				continue
			}

			// the resource it is a second copy of: one of the same kind, here or in a config this one includes, named test if there is one
			first := ""
			for _, part := range c.Full() {
				for _, other := range part.Body.Blocks {
					if other.Type == "resource" && len(other.Labels) == 2 && other.Labels[0] == block.Labels[0] && other.Labels[1] != "import" && (first == "" || other.Labels[1] == "test") {
						first = other.Labels[1]
					}
				}
			}

			if first == "" {
				continue
			}

			for name, attr := range block.Body.Attributes {
				if meta[name] {
					continue
				}

				// anything that refers to something in the Terraform is left alone. A placeholder is not that: it is filled in from the Go
				refers := false
				for _, ref := range attr.Expr.Variables() {
					refers = refers || !c.Unknown(ref.SourceRange())
				}

				if !refers {
					pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "%s is written out again in the import config: take it from %s.%s.%[1]s, so the two cannot drift apart", name, block.Labels[0], first)
				}
			}
		}
	}

	return nil, nil
}
