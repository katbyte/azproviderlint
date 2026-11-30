// Package AZN001 defines an analyzer that reports a number property whose name gives its unit without _in_.
package AZN001

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks how a number property names the unit it is counted in: after _in_, so the amount and its unit read apart and every property
// says it the same way.
var Analyzer = &analysis.Analyzer{
	Name:     "AZN001",
	Doc:      "check that a number property names its unit with _in_",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZN/AZN001_unit_without_in/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	// unit is a name that ends in a unit: what comes before it, whether _in_ joins them, and the unit.
	unit = regexp.MustCompile(`^(.+?)_(in_)?(milliseconds?|seconds?|minutes?|hours?|days?|weeks?|months?|years?|bytes|kb|mb|gb|tb|pb|kib|mib|gib|tib)$`)

	// times are the units of time, which are written in the plural.
	times = []string{"millisecond", "second", "minute", "hour", "day", "week", "month", "year"}
)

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

		// only a number has a unit to name: text such as "12h" or "P1D" carries its own
		number := false
		switch named.Obj().Name() {
		case "Int64Attribute", "Int32Attribute", "Float64Attribute", "Float32Attribute", "NumberAttribute":
			number = true

		case "Schema":
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			if lit, isLit := value.(*ast.CompositeLit); isLit {
				for _, elt := range lit.Elts {
					if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
						if kind, isSelected := kv.Value.(*ast.SelectorExpr); isSelected {
							number = number || kind.Sel.Name == "TypeInt" || kind.Sel.Name == "TypeFloat"
						}
					}
				}
			}
		}

		// an amount per unit or a count of units is not an amount in that unit: requests_per_second, number_of_days
		m := unit.FindStringSubmatch(name)
		if !number || len(m) != 4 || strings.HasSuffix(m[1], "_per") || strings.HasSuffix(m[1], "_of") {
			return
		}

		one := strings.TrimSuffix(m[3], "s")
		single := one == m[3] && slices.Contains(times, one)
		switch {
		case m[2] == "" && single:
			// a single hour or day is as likely a point on the clock or calendar as an amount: start_hour, week_day

		case m[2] == "":
			pass.Reportf(key.Pos(), "%q names its unit without _in_ - name it %q", name, m[1]+"_in_"+m[3])

		case single:
			pass.Reportf(key.Pos(), "%q names a single unit of time - name it %q", name, m[1]+"_in_"+m[3]+"s")
		}
	})

	return nil, nil
}
