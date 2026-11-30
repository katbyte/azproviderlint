// Package AZR018 defines an analyzer that reports an update that sends a PATCH with no comment saying why.
package AZR018

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"regexp"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/facts"
	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks an update for a call that sends a PATCH: a PATCH changes only what it is sent, so a value the user takes out of the config is
// never cleared, and the plan shows the same change for ever. Where the API leaves no choice, a comment has to say so.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR018",
	Doc:      "check that an update that sends a PATCH has a comment saying why",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR018_patch_update_without_reason/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer, patchAnalyzer},
	Run:      run,
}

// patchAnalyzer records which functions send a PATCH, themselves or through a function they call, so a call into the SDK can be told from here.
var patchAnalyzer = &analysis.Analyzer{
	Name:       "AZR018_patch",
	Doc:        "record which functions send a PATCH",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*patch)(nil)},
	ResultType: reflect.TypeFor[*patchSet](),
}

func init() { patchAnalyzer.Run = runPatch }

// patch is the fact: the function sends a PATCH.
type patch struct{ Sends bool }

type patchSet = facts.Set[patch, *patch]

func (*patch) AFact() {}

func (*patch) String() string { return "patch" }

// reason is a comment that says why a PATCH is used.
var reason = regexp.MustCompile(`(?s)\bPATCH\b.*\bbecause\b`)

func runPatch(pass *analysis.Pass) (any, error) {
	return facts.Run(pass, patchAnalyzer,
		func(_ *types.Func, decl *ast.FuncDecl) (*ast.BlockStmt, bool) { return decl.Body, true },
		func(known *patchSet, body *ast.BlockStmt) patch {
			sends := false
			ast.Inspect(body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					// the method is named by net/http's constant, or by what that holds
					if method, isConst := pass.TypesInfo.Uses[n].(*types.Const); isConst && method.Pkg() != nil && method.Pkg().Path() == "net/http" && method.Name() == "MethodPatch" {
						sends = true
					}

				case *ast.BasicLit:
					if text := pass.TypesInfo.Types[n].Value; text != nil && text.Kind() == constant.String && constant.StringVal(text) == "PATCH" {
						sends = true
					}

				case *ast.CallExpr:
					sends = sends || known.Get(astx.CalledFunc(pass, n)).Sends
				}

				return !sends
			})

			return patch{Sends: sends}
		})
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	known := facts.Of[patch](pass, patchAnalyzer)
	for decl, step := range lifecycle.Funcs(pass, insp) {
		file := astx.EnclosingFile(pass, decl.Pos())
		if step != lifecycle.Update || file == nil {
			continue
		}

		// the comments that give a reason, in the function or above it
		from := decl.Pos()
		if decl.Doc != nil {
			from = decl.Doc.Pos()
		}

		var reasons []token.Pos
		for _, comment := range file.Comments {
			if comment.Pos() >= from && comment.End() <= decl.End() && reason.MatchString(comment.Text()) {
				reasons = append(reasons, comment.Pos())
			}
		}

		ast.Inspect(decl.Body, func(n ast.Node) bool {
			call, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}

			// a call into another package is the request itself; one of the package's own functions is somewhere a reason may be given
			fn := astx.CalledFunc(pass, call)
			if fn == nil || fn.Pkg() == pass.Pkg || !known.Get(fn).Sends {
				return true
			}

			for _, given := range reasons {
				if given < call.Pos() {
					return true
				}
			}

			pass.Reportf(call.Pos(), "%s sends a PATCH, which cannot clear a value taken out of the config - use the PUT, or say why not in a comment: // PATCH is used here because ...", fn.Name())

			return true
		})
	}

	return nil, nil
}
