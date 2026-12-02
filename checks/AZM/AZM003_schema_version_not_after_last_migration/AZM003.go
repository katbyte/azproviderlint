// Package AZM003 defines an analyzer that reports a resource whose schema version does not follow from its state migrations.
package AZM003

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"strconv"

	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks a resource's schema version against the state migrations it registers: each migration takes state up one version, so the
// version is one more than where the last one starts, and a version with no migration from it leaves that state where it is.
var Analyzer = &analysis.Analyzer{
	Name:     "AZM003",
	Doc:      "check that a resource's schema version is one more than its last state migration",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZM/AZM003_schema_version_not_after_last_migration/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// versions are the two versions a state migration's type is named for, as in CapybaraV0ToV1; some are written V0toV1.
var versions = regexp.MustCompile(`V(\d+)[Tt]oV(\d+)$`)

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	// a constant whole number, as a schema version and the version a migration starts from are written
	number := func(e ast.Expr) (int64, bool) {
		tv := pass.TypesInfo.Types[e]
		if tv.Value == nil || tv.Value.Kind() != constant.Int {
			return 0, false
		}

		return constant.Int64Val(tv.Value)
	}

	insp.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		lit, isLit := n.(*ast.CompositeLit)
		if !isLit {
			return
		}

		// a plugin SDK resource and a typed resource's StateUpgradeData both say the version next to the migrations
		var said, migrations ast.Expr
		older := false
		for _, elt := range lit.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				continue
			}

			field, isName := kv.Key.(*ast.Ident)
			if !isName {
				continue
			}

			switch field.Name {
			case "SchemaVersion":
				said = kv.Value
			case "StateUpgraders", "Upgraders":
				migrations = kv.Value
			case "MigrateState":
				older = true
			}
		}
		if said == nil {
			return
		}

		version, isNumber := number(said)
		if !isNumber {
			return
		}

		if migrations == nil {
			if version > 0 && !older && tf.IsSchemaHelperType(pass, lit, "Resource") {
				pass.Reportf(said.Pos(), "SchemaVersion is %d but the resource has no state migrations - add one from each version before it", version)
			}

			return
		}

		// the migrations are a map from the version each starts at, written out or handed to a function that puts them in order
		if call, isCall := ast.Unparen(migrations).(*ast.CallExpr); isCall && len(call.Args) == 1 {
			migrations = call.Args[0]
		}

		byVersion, isMap := ast.Unparen(migrations).(*ast.CompositeLit)
		if !isMap || len(byVersion.Elts) == 0 {
			return
		}

		from := map[int64]bool{}
		first, last := int64(-1), int64(-1)
		for _, elt := range byVersion.Elts {
			kv, isPair := elt.(*ast.KeyValueExpr)
			if !isPair {
				return
			}

			start, isNumber := number(kv.Key)
			if !isNumber {
				return
			}

			from[start] = true
			last = max(last, start)
			if first < 0 || start < first {
				first = start
			}

			// a migration named for its versions says where it starts
			t := pass.TypesInfo.TypeOf(kv.Value)
			if t == nil {
				continue
			}
			if ptr, isPointer := types.Unalias(t).(*types.Pointer); isPointer {
				t = ptr.Elem()
			}

			named, isNamed := types.Unalias(t).(*types.Named)
			if !isNamed {
				continue
			}

			if m := versions.FindStringSubmatch(named.Obj().Name()); len(m) == 3 && m[1] != strconv.FormatInt(start, 10) {
				pass.Reportf(kv.Key.Pos(), "%s is registered as the state migration from version %d - register it under %s", named.Obj().Name(), start, m[1])
			}
		}

		for missing := first + 1; missing < last; missing++ {
			if !from[missing] {
				pass.Reportf(byVersion.Pos(), "there is no state migration from version %d, so state at that version is never upgraded", missing)
			}
		}

		if version != last+1 {
			pass.Report(analysis.Diagnostic{Pos: said.Pos(), End: said.End(), Message: fmt.Sprintf("SchemaVersion is %d but the last state migration starts from version %d - make it %d", version, last, last+1), SuggestedFixes: []analysis.SuggestedFix{{Message: "Set SchemaVersion to " + strconv.FormatInt(last+1, 10), TextEdits: []analysis.TextEdit{{Pos: said.Pos(), End: said.End(), NewText: []byte(strconv.FormatInt(last+1, 10))}}}}})
		}
	})

	return nil, nil
}
