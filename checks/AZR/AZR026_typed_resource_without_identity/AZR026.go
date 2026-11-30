// Package AZR026 defines an analyzer that reports a typed resource that has no resource identity.
package AZR026

import (
	"go/types"

	"github.com/katbyte/azproviderlint/lib/lifecycle"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks that a typed resource has a resource identity: it is what lets a resource be imported by its parts rather than a long ID, and
// what listing resources is built on.
var Analyzer = &analysis.Analyzer{
	Name:     "AZR026",
	Doc:      "check that a typed resource has an identity",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZR/AZR026_typed_resource_without_identity/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	// a typed resource is a type with a create; a data source has none
	for decl, step := range lifecycle.Funcs(pass, insp) {
		if step != lifecycle.Create || decl.Recv == nil || len(decl.Recv.List) != 1 {
			continue
		}

		t := pass.TypesInfo.TypeOf(decl.Recv.List[0].Type)
		if t == nil {
			continue
		}
		if ptr, isPointer := t.(*types.Pointer); isPointer {
			t = ptr.Elem()
		}

		resource, isNamed := types.Unalias(t).(*types.Named)
		if !isNamed {
			continue
		}

		if identity, _, _ := types.LookupFieldOrMethod(resource, true, pass.Pkg, "Identity"); identity == nil {
			pass.Reportf(resource.Obj().Pos(), "%s has no resource identity - add an Identity method that returns its ID type, and set the identity in create and read", resource.Obj().Name())
		}
	}

	return nil, nil
}
