package description

import (
	"go/ast"
	"go/types"
	"path"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	resources          = "resources"
	functions          = "functions"
	actions            = "actions"
	ephemeralResources = "ephemeral-resources"
	listResources      = "list-resources"
	properties         = "properties"
	lists              = "lists"
	sets               = "sets"
)

// Places are the kinds of thing a description can be on, as a check's settings name them.
var Places = []string{resources, functions, actions, ephemeralResources, listResources, properties, lists, sets}

// frameworkPlaces is the place of a framework schema, by the folder its package is in. One not here is a resource's, or a data source's.
var frameworkPlaces = map[string]string{"action": actions, "ephemeral": ephemeralResources, "list": listResources}

// Place says what a description is on, out of Places, and for a property that is a list or a set, which of the two. A typed resource's
// Description() is its resource's.
func (f Found) Place(pass *analysis.Pass) (place, holds string) {
	if f.Owner == nil && f.Via == nil {
		return resources, ""
	}

	return PlaceOf(pass, f.Owner)
}

// PlaceOf says what a schema value describes, out of Places, and for a property that is a list or a set, which of the two. A function, an action, an
// ephemeral resource or a list resource is its own place; every other schema or resource is a resource's, and anything else a property's.
func PlaceOf(pass *analysis.Pass, owner *ast.CompositeLit) (place, holds string) {
	if owner == nil {
		return properties, ""
	}

	t := pass.TypesInfo.TypeOf(owner)
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}

	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return properties, ""
	}

	name := named.Obj().Name()
	switch {
	case name == "Definition":
		return functions, ""

	case name == "Resource":
		return resources, ""

	case name == "Schema" && strings.Contains(named.Obj().Pkg().Path(), "/terraform-plugin-framework"):
		if of := frameworkPlaces[path.Base(path.Dir(named.Obj().Pkg().Path()))]; of != "" {
			return of, ""
		}

		return resources, ""

	case name == "Schema":
		for _, elt := range owner.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				key, _ := kv.Key.(*ast.Ident)
				value, _ := ast.Unparen(kv.Value).(*ast.SelectorExpr)
				if key != nil && key.Name == "Type" && value != nil {
					holds = map[string]string{"TypeList": lists, "TypeSet": sets}[value.Sel.Name]
				}
			}
		}

	case strings.HasPrefix(name, "List"):
		holds = lists

	case strings.HasPrefix(name, "Set"):
		holds = sets
	}

	return properties, holds
}
