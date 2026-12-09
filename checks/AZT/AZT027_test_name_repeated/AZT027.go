// Package AZT027 defines an analyzer that reports a name typed out again in a test's Terraform where a reference belongs.
package AZT027

import (
	"go/types"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/checks/azignore"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test's Terraform refers to a resource it makes, and does not type the resource's name out again. With the name typed
// out Terraform sees no link between the two, so it may read or make one before the other exists, and the test fails now and then.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT027",
	Doc:      "check that a test's Terraform refers to a resource it makes, and does not repeat its name",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT027_test_name_repeated/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

// the kind of block that reads something
const data = "data"

// a resource and the name it is made with
type named struct {
	kind, label, name string
}

func run(pass *analysis.Pass) (any, error) {
	ignored := azignore.Lines(pass, "AZT027")

	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Ignored(pass, ignored) {
			continue
		}

		// every resource the config makes, and the ones in what it includes
		var made []named
		for _, part := range c.Full() {
			for _, block := range part.Body.Blocks {
				if block.Type != "resource" || len(block.Labels) != 2 {
					continue
				}

				if attr, ok := block.Body.Attributes["name"]; ok {
					if name := written(part, attr.Expr); name != "" {
						made = append(made, named{kind: block.Labels[0], label: block.Labels[1], name: name})
					}
				}
			}
		}

		report := func(attr *hclsyntax.Attribute, of named) {
			pass.Reportf(c.Pos(attr.Expr.Range().Start.Byte), "%s repeats the name of %s.%s: write %[2]s.%[3]s.name, so Terraform knows one comes after the other", attr.Name, of.kind, of.label)
		}

		for _, block := range c.Body.Blocks {
			if len(block.Labels) != 2 || (block.Type != "resource" && block.Type != data) {
				continue
			}

			// a data source that reads a resource the config makes, by a name typed out again
			if attr, ok := block.Body.Attributes["name"]; ok && block.Type == data {
				if name := written(c, attr.Expr); name != "" {
					for _, of := range made {
						if of.kind == block.Labels[0] && of.name == name {
							report(attr, of)
							break
						}
					}
				}
			}

			// resource_group_name, storage_account_name and the like: the name of a resource of the kind the property is named for
			_ = hclsyntax.VisitAll(block.Body, func(n hclsyntax.Node) hcl.Diagnostics {
				attr, ok := n.(*hclsyntax.Attribute)
				if !ok || !strings.HasSuffix(attr.Name, "_name") {
					return nil
				}

				name := written(c, attr.Expr)
				if name == "" {
					return nil
				}

				kind := "_" + strings.TrimSuffix(attr.Name, "_name")
				for _, of := range made {
					if of.name == name && strings.HasSuffix(of.kind, kind) && (of.kind != block.Labels[0] || of.label != block.Labels[1] || block.Type == data) {
						report(attr, of)
						break
					}
				}

				return nil
			})
		}
	}

	return nil, nil
}

// written returns a string as it is written, with each placeholder in it swapped for the Go value that fills it, so that two strings filled
// the same way compare equal. It is empty for anything but a string, and for one with a placeholder whose value cannot be told.
func written(c *testconfig.Config, expr hclsyntax.Expression) string {
	if _, ok := expr.(*hclsyntax.TemplateExpr); !ok {
		return ""
	}

	at := expr.Range()
	text := c.Text(at)
	if !strings.HasPrefix(text, `"`) || len(text) <= 2 {
		return ""
	}

	var out strings.Builder
	from := at.Start.Byte
	for _, v := range c.Verbs {
		if v.Start < at.Start.Byte || v.End > at.End.Byte {
			continue
		}

		if v.Arg == nil {
			return ""
		}

		out.WriteString(c.Text(hcl.Range{Start: hcl.Pos{Byte: from}, End: hcl.Pos{Byte: v.Start}}))
		out.WriteString("\x00" + types.ExprString(v.Arg) + "\x00")
		from = v.End
	}

	out.WriteString(c.Text(hcl.Range{Start: hcl.Pos{Byte: from}, End: at.End}))

	return out.String()
}
