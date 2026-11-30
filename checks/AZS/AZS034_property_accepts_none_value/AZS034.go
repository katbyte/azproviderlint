// Package AZS034 defines an analyzer that reports a property that accepts a value which only means nothing is set, such as None.
package AZS034

import (
	"flag"
	"go/ast"
	"go/constant"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the values a property's validation lists for one that only means nothing is set: Terraform already has a way to say that, which
// is to leave the property out.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS034",
	Doc:      "check that a property does not accept None, Off or Default as a value",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS034_property_accepts_none_value/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// values are the values reported, whatever their case: the ones set, or None, Off and Default when none is.
var values []string

func init() {
	Analyzer.Flags.Init("AZS034", flag.ContinueOnError)
	Analyzer.Flags.Func("value", "a value to report in place of None, Off and Default; repeat or comma-separate for several", func(s string) error {
		for value := range strings.SplitSeq(s, ",") {
			values = append(values, strings.TrimSpace(value))
		}

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	reported := values
	if len(reported) == 0 {
		reported = []string{"None", "Off", "Default"}
	}

	insp.WithStack([]ast.Node{(*ast.KeyValueExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		kv, isPair := n.(*ast.KeyValueExpr)
		if !isPair || !push {
			return true
		}

		// a plugin SDK property's validation, or a framework attribute's
		field, isName := kv.Key.(*ast.Ident)
		if !isName || (field.Name != "ValidateFunc" && field.Name != "Validators") {
			return true
		}

		// its name is the key its schema sits under: the schema is the literal this field is in, and the key is past any & above that
		property := ""
		at := len(stack) - 3
		for at >= 0 {
			if _, isRef := stack[at].(*ast.UnaryExpr); !isRef {
				break
			}
			at--
		}

		if parent, isPair := stack[max(at, 0)].(*ast.KeyValueExpr); isPair {
			if name := pass.TypesInfo.Types[parent.Key]; name.Value != nil && name.Value.Kind() == constant.String {
				property = constant.StringVal(name.Value)
			}
		}

		ast.Inspect(kv.Value, func(n ast.Node) bool {
			var listed []ast.Expr
			switch n := n.(type) {
			case *ast.CallExpr:
				// a constant turned into a string was read where it is listed, and a check that turns values away lists what it does not accept
				if fn := astx.CalledFunc(pass, n); pass.TypesInfo.Types[n.Fun].IsType() || (fn != nil && (strings.Contains(fn.Name(), "Not") || strings.HasPrefix(fn.Name(), "None"))) {
					return false
				}

				listed = n.Args

			case *ast.CompositeLit:
				listed = n.Elts
			}

			for _, value := range listed {
				text := pass.TypesInfo.Types[value]
				if text.Value == nil || text.Value.Kind() != constant.String || !slices.ContainsFunc(reported, func(v string) bool { return strings.EqualFold(v, constant.StringVal(text.Value)) }) {
					continue
				}

				if property == "" {
					pass.Reportf(value.Pos(), "property accepts %q - leave the property out to mean it", constant.StringVal(text.Value))

					continue
				}

				pass.Reportf(value.Pos(), "%q accepts %q - leave the property out to mean it", property, constant.StringVal(text.Value))
			}

			return true
		})

		return true
	})

	return nil, nil
}
