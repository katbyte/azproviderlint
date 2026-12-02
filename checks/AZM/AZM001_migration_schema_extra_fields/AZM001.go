// Package AZM001 defines an analyzer that reports a state migration's schema that says more than what shape old state was.
package AZM001

import (
	"go/ast"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the schemas in a state migration for fields that only matter to a config: old state is read with the schema, never checked
// against it, so a default, a validation or a ForceNew there does nothing and goes stale.
var Analyzer = &analysis.Analyzer{
	Name:     "AZM001",
	Doc:      "check that a state migration's schema keeps only what shape old state was",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZM/AZM001_migration_schema_extra_fields/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// kept are the fields that say what shape old state was.
var kept = []string{"Type", "Required", "Optional", "Computed", "Elem", "Set", "ConfigMode"}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || !tf.InStateMigration(pass) {
		return nil, nil
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit, isLit := n.(*ast.CompositeLit)
		if !isLit || !tf.IsSchemaHelperType(pass, lit, "Schema") {
			return
		}

		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			field, isName := kv.Key.(*ast.Ident)
			if !isName || slices.Contains(kept, field.Name) {
				continue
			}

			// the field goes with its line or lines when nothing else shares them
			file := pass.Fset.File(kv.Pos())
			edit := analysis.TextEdit{Pos: kv.Pos(), End: kv.End()}
			if src, err := pass.ReadFile(file.Name()); err == nil && file.Line(kv.End()) < file.LineCount() {
				from, to := file.LineStart(file.Line(kv.Pos())), file.LineStart(file.Line(kv.End())+1)
				rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(src[file.Offset(kv.End()):file.Offset(to)])), ","))
				if strings.TrimSpace(string(src[file.Offset(from):file.Offset(kv.Pos())])) == "" && (rest == "" || strings.HasPrefix(rest, "//")) {
					edit = analysis.TextEdit{Pos: from, End: to}
				}
			}

			pass.Report(analysis.Diagnostic{Pos: kv.Pos(), End: kv.End(), Message: "a state migration's schema does not need " + field.Name + " - remove it", SuggestedFixes: []analysis.SuggestedFix{{Message: "Remove " + field.Name, TextEdits: []analysis.TextEdit{edit}}}})
		}
	})

	return nil, nil
}
