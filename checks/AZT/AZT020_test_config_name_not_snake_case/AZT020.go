// Package AZT020 defines an analyzer that reports a name in a test's Terraform that is not snake_case.
package AZT020

import (
	"regexp"

	"github.com/hashicorp/hcl/v2"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that the names a test's Terraform gives its resources, data sources, variables, outputs, modules and locals are snake_case,
// which is how Terraform's own style names them.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT020",
	Doc:      "check that names in a test's Terraform are snake_case",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT020_test_config_name_not_snake_case/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// lower case letters and digits, in words joined by one underscore
var snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// which label of each kind of block is the name its author chose
var nameLabel = map[string]int{"resource": 1, "data": 1, "ephemeral": 1, "variable": 0, "output": 0, "module": 0}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT020")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// a name with a part filled in at run time is not known here
		check := func(kind, name string, at hcl.Range) {
			if !c.Unknown(at) && !snakeCase.MatchString(name) {
				pass.Reportf(c.Pos(at.Start.Byte), "%s name %q is not snake_case", kind, name)
			}
		}

		for _, block := range c.Body.Blocks {
			if block.Type == "locals" {
				for _, attr := range block.Body.Attributes {
					check("local", attr.Name, attr.NameRange)
				}

				continue
			}

			if label, ok := nameLabel[block.Type]; ok && label < len(block.Labels) {
				check(block.Type, block.Labels[label], block.LabelRanges[label])
			}
		}
	}

	return nil, nil
}
