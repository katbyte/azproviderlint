// Package AZN005 defines an analyzer that reports a property whose name uses an abbreviation the settings list.
package AZN005

import (
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks a property's name for a word the settings list as an abbreviation: rg_name reads as resource_group_name only to someone who
// already knows, and a config is read by people who do not. It reports nothing until a list is set.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN005",
	Doc:      "check that a property name does not use an abbreviation from the list set",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN005_abbreviated_property_name/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// abbreviations are the words reported, each with the words it stands for.
var abbreviations = map[string]string{}

func init() {
	Analyzer.Flags.Init("AZN005", flag.ContinueOnError)
	Analyzer.Flags.Func("abbreviation", "an abbreviation and what it stands for, as rg=resource_group; repeat or comma-separate for several", func(s string) error {
		for pair := range strings.SplitSeq(s, ",") {
			short, full, found := strings.Cut(strings.TrimSpace(pair), "=")
			if !found || short == "" || full == "" || strings.Contains(short, "_") {
				return fmt.Errorf("%q is not an abbreviation and what it stands for, such as rg=resource_group", pair)
			}

			abbreviations[short] = full
		}

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// a state migration's schema is what old state looked like, names and all
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		// a property is named where a map of them is written out, and where one is added to a map later
		var key, value ast.Expr
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			key, value = n.Key, n.Value

		case *ast.AssignStmt:
			if at, isIndex := n.Lhs[0].(*ast.IndexExpr); len(n.Lhs) == 1 && len(n.Rhs) == 1 && isIndex {
				key, value = at.Index, n.Rhs[0]
			}
		}
		if value == nil || pass.TypesInfo.TypeOf(value) == nil {
			return
		}

		// the plugin SDK and the framework both keep their schema types in a package named schema
		t := pass.TypesInfo.TypeOf(value)
		if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		named, isNamed := types.Unalias(t).(*types.Named)
		called := pass.TypesInfo.Types[key]
		if !isNamed || named.Obj().Pkg() == nil || named.Obj().Pkg().Name() != "schema" || (named.Obj().Name() != "Schema" && !strings.HasSuffix(named.Obj().Name(), "Attribute") && !strings.HasSuffix(named.Obj().Name(), "Block")) || called.Value == nil || called.Value.Kind() != constant.String {
			return
		}

		name := constant.StringVal(called.Value)

		words := strings.Split(name, "_")
		for i, word := range words {
			if full, short := abbreviations[word]; short {
				words[i] = full
			}
		}

		if full := strings.Join(words, "_"); full != name {
			pass.Reportf(key.Pos(), "%q uses an abbreviation - name it %q", name, full)
		}
	})

	return nil, nil
}
