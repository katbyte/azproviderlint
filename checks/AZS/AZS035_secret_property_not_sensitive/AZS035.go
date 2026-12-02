// Package AZS035 defines an analyzer that reports a property named for a secret that is not marked sensitive.
package AZS035

import (
	"flag"
	"go/ast"
	"go/constant"
	"regexp"
	"slices"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a text property named for a secret, such as a password, key or connection string, is marked sensitive: one that is not is
// printed in every plan and in the logs of whatever runs Terraform.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS035",
	Doc:      "check that a property named for a secret is sensitive",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS035_secret_property_not_sensitive/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	// secret is how a property holding a secret is named when no name is set: it ends in password or secret, connection_string, a kind of key
	// that is only ever secret, or a token or URL that lets its holder in. A bare key or token is left out, as a public_key or validation_token is
	// meant to be seen.
	secret = []*regexp.Regexp{
		regexp.MustCompile(`(^|_)(password|secret)$`),
		regexp.MustCompile(`(^|_)connection_string$`),
		regexp.MustCompile(`(^|_)(access|account|primary|secondary|shared|api|private|client|policy|sas|authorization|readonly|extension)_key$`),
		regexp.MustCompile(`(^|_)((access|sas|refresh|oidc|request|auth|api|tenant|repository)_token|sas_url)$`),
	}

	// names are what a property holding a secret may be named, in place of secret.
	names []*regexp.Regexp
)

func init() {
	Analyzer.Flags.Init("AZS035", flag.ContinueOnError)
	Analyzer.Flags.Func("name", "a regular expression for the name of a property that holds a secret, in place of the built-in ones; repeat for several", func(s string) error {
		pattern, err := regexp.Compile(s)
		if err != nil {
			return err
		}
		names = append(names, pattern)

		return nil
	})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	held := names
	if len(held) == 0 {
		held = secret
	}

	insp.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		// a property is named where a map of them is written out, and where one is added to a map later
		var name, value ast.Expr
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			name, value = n.Key, n.Value

		case *ast.AssignStmt:
			if at, isIndex := n.Lhs[0].(*ast.IndexExpr); len(n.Lhs) == 1 && len(n.Rhs) == 1 && isIndex {
				name, value = at.Index, n.Rhs[0]
			}
		}
		if value == nil {
			return
		}

		if ref, isRef := value.(*ast.UnaryExpr); isRef {
			value = ref.X
		}

		lit, isLit := value.(*ast.CompositeLit)
		called := pass.TypesInfo.Types[name]
		if !isLit || called.Value == nil || called.Value.Kind() != constant.String || !slices.ContainsFunc(held, func(pattern *regexp.Regexp) bool { return pattern.MatchString(constant.StringVal(called.Value)) }) {
			return
		}

		fields := map[string]ast.Expr{}
		for _, elt := range lit.Elts {
			if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
				if field, isName := kv.Key.(*ast.Ident); isName {
					fields[field.Name] = kv.Value
				}
			}
		}

		// text only: a block or a flag named for a secret holds none itself
		text := false
		switch {
		case tf.IsSchemaHelperType(pass, lit, "Schema"):
			if kind, isSelected := fields["Type"].(*ast.SelectorExpr); isSelected {
				text = kind.Sel.Name == "TypeString"
			}

		case tf.IsSchemaHelperType(pass, lit, "StringAttribute"):
			text = true
		}

		// a write-only value is never kept, so there is nothing of it to print
		if !text || astx.IsTrueConstant(pass, fields["Sensitive"]) || astx.IsTrueConstant(pass, fields["WriteOnly"]) {
			return
		}

		pass.Reportf(name.Pos(), "%q is named for a secret but is not sensitive - set Sensitive: true", constant.StringVal(called.Value))
	})

	return nil, nil
}
