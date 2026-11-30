// Package AZN003 defines an analyzer that reports a property whose name ends in a word that adds nothing, such as _properties.
package AZN003

import (
	"flag"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks a property's name for a last word that adds nothing: firewall_properties says no more than firewall, and the longer name is
// what every config then has to write.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN003",
	Doc:      "check that a property name does not end in a filler word such as _properties",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN003_filler_word_suffix/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// words are the last words reported: the ones set, or properties when none is.
var words []string

func init() {
	Analyzer.Flags.Init("AZN003", flag.ContinueOnError)
	Analyzer.Flags.Func("word", "a last word to report in place of properties; repeat or comma-separate for several", func(s string) error {
		for word := range strings.SplitSeq(s, ",") {
			words = append(words, strings.TrimSpace(word))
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

	filler := words
	if len(filler) == 0 {
		filler = []string{"properties"}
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

		for _, word := range filler {
			if rest, found := strings.CutSuffix(name, "_"+word); found && rest != "" {
				pass.Reportf(key.Pos(), "%q ends in a word that adds nothing - name it %q", name, rest)

				return
			}
		}
	})

	return nil, nil
}
