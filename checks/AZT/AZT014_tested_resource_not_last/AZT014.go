// Package AZT014 defines an analyzer that reports a test config where the resource the test is for is not the last thing in it.
package AZT014

import (
	"go/ast"
	"go/constant"
	"go/token"
	"regexp"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"golang.org/x/tools/go/analysis"
)

// Analyzer checks where a test config puts the resource or data source the test is for: last, after everything it needs, so a reader finds it in
// the same place in every config.
var Analyzer = &analysis.Analyzer{
	Name: "AZT014",
	Doc:  "check that the resource a test is for is last in each of its configs",
	URL:  "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT014_tested_resource_not_last/README.md",
	Run:  run,
}

// block is where a resource or data source starts in a config: which of the two, its type and its label.
var block = regexp.MustCompile(`(?m)^(resource|data)\s+"([a-z0-9_]+)"\s+"([^"]+)"\s*\{`)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		// what the file's tests are for is what they build their test data for, written as a config refers to it
		var tested []string
		var configs []*ast.BasicLit
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING && strings.HasPrefix(n.Value, "`") {
					configs = append(configs, n)
				}

			case *ast.CallExpr:
				if fn := astx.CalledFunc(pass, n); fn == nil || fn.Name() != "BuildTestData" || len(n.Args) != 3 {
					return true
				}

				kind, label := pass.TypesInfo.Types[n.Args[1]].Value, pass.TypesInfo.Types[n.Args[2]].Value
				if kind != nil && label != nil && kind.Kind() == constant.String && label.Kind() == constant.String {
					tested = append(tested, constant.StringVal(kind)+"."+constant.StringVal(label))
				}
			}

			return true
		})

		for _, config := range configs {
			found := block.FindAllStringSubmatchIndex(config.Value, -1)
			if len(found) < 2 {
				continue
			}

			// a data source is referred to with data. in front, a resource with nothing
			name := func(at []int) string {
				return strings.TrimPrefix(config.Value[at[2]:at[3]]+".", "resource.") + config.Value[at[4]:at[5]] + "." + config.Value[at[6]:at[7]]
			}

			last := name(found[len(found)-1])
			if slices.Contains(tested, last) {
				continue
			}

			// reported where the config starts, as a comment to ignore it cannot go inside the config
			for _, at := range found[:len(found)-1] {
				if slices.Contains(tested, name(at)) {
					pass.Reportf(config.Pos(), "%s is what this test is for - put it last in the config, after %s", name(at), last)
				}
			}
		}
	}

	return nil, nil
}
