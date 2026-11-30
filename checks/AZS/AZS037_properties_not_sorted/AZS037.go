// Package AZS037 defines an analyzer that reports a property that is out of A-Z order among the others of its kind.
package AZS037

import (
	"flag"
	"go/ast"
	"go/constant"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/property"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the order properties are written in: required ones A-Z, then optional ones, then computed ones, so a property is found where
// a reader looks for it and the docs, which follow the schema, read the same way for every resource.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS037",
	Doc:      "check that required, optional and computed properties are each sorted A-Z",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS037_properties_not_sorted/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer, property.Analyzer},
	Run:      run,
}

// unsorted are the properties no order is asked of: the parts of the ID and the location, which go first, and tags, which goes last. first are
// the ones the options add to them.
var (
	unsorted = map[string]bool{"name": true, "resource_group_name": true, "location": true, "tags": true}
	first    = map[string]bool{}
)

func init() {
	Analyzer.Flags.Init("AZS037", flag.ContinueOnError)
	Analyzer.Flags.Func("first", "another property that goes ahead of the sorted ones, such as the ID of what a resource belongs to; repeat for several", func(name string) error {
		first[name] = true

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		properties, isLit := n.(*ast.CompositeLit)
		if !isLit {
			return
		}

		// the names seen so far of each kind, in the order written
		seen := map[string][]string{}
		for _, elt := range properties.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			name := pass.TypesInfo.Types[kv.Key].Value
			if name == nil || name.Kind() != constant.String || unsorted[constant.StringVal(name)] || first[constant.StringVal(name)] {
				continue
			}

			// what kind it is, from a property a function hands back or one written out
			var required, optional, computed bool
			if given, isGiven := property.Of(pass, kv.Value); isGiven {
				required, optional, computed = given.Required, given.Optional, given.Computed
			} else {
				value := kv.Value
				if ref, isRef := value.(*ast.UnaryExpr); isRef {
					value = ref.X
				}

				lit, isWritten := value.(*ast.CompositeLit)
				if !isWritten || !tf.IsSchemaHelperType(pass, lit, "Schema") {
					continue
				}

				for _, field := range lit.Elts {
					if set, isSet := field.(*ast.KeyValueExpr); isSet {
						if key, isName := set.Key.(*ast.Ident); isName && astx.IsTrueConstant(pass, set.Value) {
							required, optional, computed = required || key.Name == "Required", optional || key.Name == "Optional", computed || key.Name == "Computed"
						}
					}
				}
			}

			kind := "computed"
			switch {
			case required:
				kind = "required"
			case optional:
				kind = "optional"
			case !computed:
				continue
			}

			// out of order when it sorts ahead of the one before it; where it goes is ahead of the first that sorts after it
			before := seen[kind]
			seen[kind] = append(seen[kind], constant.StringVal(name))
			if len(before) == 0 || before[len(before)-1] <= constant.StringVal(name) {
				continue
			}

			for _, earlier := range before {
				if earlier > constant.StringVal(name) {
					pass.Reportf(kv.Key.Pos(), "%q is out of order - %s properties are sorted A-Z, so it goes before %q", constant.StringVal(name), kind, earlier)

					break
				}
			}
		}
	})

	return nil, nil
}
