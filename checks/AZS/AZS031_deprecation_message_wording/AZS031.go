// Package AZS031 defines an analyzer that reports a property's deprecation message that is not worded as agreed.
package AZS031

import (
	"flag"
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the message a deprecated property shows the user: worded one way, it always says which property, what replaces it and which
// version removes it, and can be found by a search when that version comes.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS031",
	Doc:      "check that a property's deprecation message uses the agreed wording",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS031_deprecation_message_wording/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	// agreed is the wording azurerm's guides give, used when no pattern is set: the property or "This property", that it has been deprecated or
	// renamed and in favour of what, and the major version that removes it.
	agreed = regexp.MustCompile("^(?:`[^`]+`|[Tt]his property) has been (?:deprecated(?: in favour of `[^`]+`(?:(?:,| and|, and) `[^`]+`)*)?|renamed to `[^`]+`) and will be removed in v\\d+\\.0 of the (?:AzureRM )?(?i:provider)")

	// leading is the property a message starts by naming.
	leading = regexp.MustCompile("^`([^`]+)`")

	// patterns are what a message may match in place of agreed.
	patterns []*regexp.Regexp
)

func init() {
	Analyzer.Flags.Init("AZS031", flag.ContinueOnError)
	Analyzer.Flags.Func("pattern", "a regular expression a deprecation message may match, in place of the built-in wording; repeat for several", func(s string) error {
		pattern, err := regexp.Compile(s)
		if err != nil {
			return err
		}
		patterns = append(patterns, pattern)

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	insp.WithStack([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		lit, isLit := n.(*ast.CompositeLit)
		if !isLit || !push || pass.TypesInfo.TypeOf(lit) == nil {
			return true
		}

		// a plugin SDK property or a framework attribute or block, not a resource, whose message is about the whole resource
		t := pass.TypesInfo.TypeOf(lit)
		if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		named, isNamed := types.Unalias(t).(*types.Named)
		if !isNamed || named.Obj().Pkg() == nil || named.Obj().Pkg().Name() != "schema" || (named.Obj().Name() != "Schema" && !strings.HasSuffix(named.Obj().Name(), "Attribute") && !strings.HasSuffix(named.Obj().Name(), "Block")) {
			return true
		}

		// the property's name is the key its schema sits under, in a map or where it is added to one later
		at := len(stack) - 2
		for at >= 0 {
			if _, isRef := stack[at].(*ast.UnaryExpr); !isRef {
				break
			}
			at--
		}

		var key ast.Expr
		if at >= 0 {
			switch parent := stack[at].(type) {
			case *ast.KeyValueExpr:
				key = parent.Key
			case *ast.AssignStmt:
				if index, isIndex := parent.Lhs[0].(*ast.IndexExpr); isIndex {
					key = index.Index
				}
			}
		}

		property := ""
		if name := pass.TypesInfo.Types[key]; key != nil && name.Value != nil && name.Value.Kind() == constant.String {
			property = constant.StringVal(name.Value)
		}

		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			said := pass.TypesInfo.Types[kv.Value]
			if field, isName := kv.Key.(*ast.Ident); !isName || (field.Name != "Deprecated" && field.Name != "DeprecationMessage") || said.Value == nil || said.Value.Kind() != constant.String || constant.StringVal(said.Value) == "" {
				continue
			}

			message := constant.StringVal(said.Value)
			switch {
			case len(patterns) == 0 && !agreed.MatchString(message):
				pass.Reportf(kv.Value.Pos(), "deprecation message is not worded as agreed - write \"`old` has been deprecated in favour of `new` and will be removed in vX.0 of the AzureRM Provider\"")

			case len(patterns) > 0 && !slices.ContainsFunc(patterns, func(pattern *regexp.Regexp) bool { return pattern.MatchString(message) }):
				pass.Reportf(kv.Value.Pos(), "deprecation message matches none of the patterns it may")

			default:
				// a message that starts by naming a property names its own, by its name or its full path
				if m := leading.FindStringSubmatch(message); len(m) == 2 && property != "" && m[1] != property && !strings.HasSuffix(m[1], "."+property) {
					pass.Reportf(kv.Value.Pos(), "deprecation message names `%s` but the property is `%s`", m[1], property)
				}
			}
		}

		return true
	})

	return nil, nil
}
