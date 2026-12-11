// Package AZP009 defines an analyzer that reports a resource or data source with sensitive values Azure fills in that has no ephemeral resource to
// read them.
package AZP009

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
)

// Analyzer checks that a sensitive value Azure fills in, such as an account's keys, can be read without keeping it in state: an ephemeral resource
// reads it when it is needed and never stores it. It reports where the resource or data source is registered, as that is where the provider's
// ephemeral resources are known.
var Analyzer = &analysis.Analyzer{
	Name:      "AZP009",
	Doc:       "check that a resource or data source with sensitive values Azure fills in has an ephemeral resource to read them",
	URL:       "https://github.com/katbyte/azproviderlint/blob/main/checks/AZP/AZP009_sensitive_value_no_ephemeral_resource/README.md",
	FactTypes: []analysis.Fact{(*fillsIn)(nil), (*ephemerals)(nil)},
	Run:       run,
}

// fillsIn is the fact on a resource or data source whose schema has sensitive values Azure fills in: on the function that builds a plugin sdk one,
// or on the type of a typed one. Name is the type's own name, which a function does not know.
type fillsIn struct {
	Name       string
	Properties []string
}

func (*fillsIn) AFact() {}

func (f *fillsIn) String() string { return "fills in " + strings.Join(f.Properties, ", ") }

// ephemerals is the fact on a package that holds ephemeral resources: their names, and whether one has a name that could not be read.
type ephemerals struct {
	Names   []string
	Unknown bool
}

func (*ephemerals) AFact() {}

func (e *ephemerals) String() string { return "ephemeral " + strings.Join(e.Names, ", ") }

// registrations are the methods a service registers its resources and data sources with.
var registrations = map[string]bool{"SupportedResources": true, "SupportedDataSources": true, "Resources": true, "DataSources": true, "FrameworkResources": true, "FrameworkDataSources": true}

func run(pass *analysis.Pass) (any, error) {
	if tf.InStateMigration(pass) {
		return nil, nil
	}

	// the sensitive values a body's schemas say Azure fills in: computed ones, those the user can also set included, that are not on their way out
	filled := func(body ast.Node) []string {
		var found []string
		ast.Inspect(body, func(n ast.Node) bool {
			kv, isPair := n.(*ast.KeyValueExpr)
			if !isPair {
				return true
			}

			value := kv.Value
			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			name := pass.TypesInfo.Types[kv.Key].Value
			lit, isLit := value.(*ast.CompositeLit)
			if name == nil || name.Kind() != constant.String || !isLit {
				return true
			}

			t := pass.TypesInfo.TypeOf(lit)
			if ptr, isPtr := types.Unalias(t).(*types.Pointer); isPtr {
				t = ptr.Elem()
			}
			if named, isNamed := types.Unalias(t).(*types.Named); !isNamed || named.Obj().Pkg() == nil || named.Obj().Pkg().Name() != "schema" {
				return true
			}

			fields := map[string]ast.Expr{}
			for _, elt := range lit.Elts {
				if field, isField := elt.(*ast.KeyValueExpr); isField {
					if key, isIdent := field.Key.(*ast.Ident); isIdent {
						fields[key.Name] = field.Value
					}
				}
			}

			gone := fields["Deprecated"] != nil || fields["DeprecationMessage"] != nil
			if astx.IsTrueConstant(pass, fields["Computed"]) && astx.IsTrueConstant(pass, fields["Sensitive"]) && !gone {
				found = append(found, constant.StringVal(name))
			}

			return true
		})

		return found
	}

	// what each typed resource's methods say, the ephemeral resources here, and the methods resources are registered with
	typed := map[*types.TypeName]*fillsIn{}
	var own ephemerals
	var registered []*ast.FuncDecl
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if !isFunc || fn.Body == nil {
				continue
			}

			obj, isObj := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if !isObj {
				continue
			}

			// a function that builds a plugin sdk resource
			sig := obj.Signature()
			if sig.Recv() == nil {
				if found := filled(fn.Body); len(found) > 0 && sig.Results().Len() == 1 {
					pass.ExportObjectFact(obj, &fillsIn{Properties: found})
				}

				continue
			}

			recv := sig.Recv().Type()
			if ptr, isPtr := types.Unalias(recv).(*types.Pointer); isPtr {
				recv = ptr.Elem()
			}
			owner, isNamed := types.Unalias(recv).(*types.Named)
			if !isNamed {
				continue
			}

			switch name := fn.Name.Name; {
			case registrations[name] && tf.RegistrationReturnShape(pass, fn):
				registered = append(registered, fn)

			// an ephemeral resource says its name in its Metadata, given the provider's to start it with
			case name == "Metadata" && sig.Params().Len() == 3 && strings.HasSuffix(types.TypeString(sig.Params().At(2).Type(), nil), "/ephemeral.MetadataResponse"):
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					set, isSet := n.(*ast.AssignStmt)
					if !isSet || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
						return true
					}
					if field, isField := set.Lhs[0].(*ast.SelectorExpr); !isField || field.Sel.Name != "TypeName" {
						return true
					}

					value := set.Rhs[0]
					if sum, isSum := value.(*ast.BinaryExpr); isSum && sum.Op == token.ADD {
						value = sum.Y
					}
					if tv := pass.TypesInfo.Types[value].Value; tv != nil && tv.Kind() == constant.String {
						own.Names = append(own.Names, constant.StringVal(tv))
					} else {
						own.Unknown = true
					}

					return false
				})

			case name == "ResourceType", name == "Arguments", name == "Attributes", name == "Schema":
				fact := typed[owner.Obj()]
				if fact == nil {
					fact = &fillsIn{}
					typed[owner.Obj()] = fact
				}

				if name != "ResourceType" {
					fact.Properties = append(fact.Properties, filled(fn.Body)...)
					continue
				}

				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if ret, isRet := n.(*ast.ReturnStmt); isRet && len(ret.Results) == 1 {
						if tv := pass.TypesInfo.Types[ret.Results[0]].Value; tv != nil && tv.Kind() == constant.String {
							fact.Name = constant.StringVal(tv)
						}
					}

					return true
				})
			}
		}
	}

	for owner, fact := range typed {
		if fact.Name != "" && len(fact.Properties) > 0 {
			pass.ExportObjectFact(owner, fact)
		}
	}

	// the ephemeral resources of the packages this one imports, and its own
	known := own
	for _, f := range pass.AllPackageFacts() {
		if more, isEphemeral := f.Fact.(*ephemerals); isEphemeral {
			known.Names, known.Unknown = append(known.Names, more.Names...), known.Unknown || more.Unknown
		}
	}
	if len(own.Names) > 0 || own.Unknown {
		pass.ExportPackageFact(&own)
	}

	// a name could be any of the resources, so none is reported
	if known.Unknown {
		return nil, nil
	}

	// an ephemeral resource is the resource's when its name is the resource's or starts with it; a name given after the provider's has no prefix
	covered := func(name string) bool {
		_, bare, _ := strings.Cut(name, "_")
		return slices.ContainsFunc(known.Names, func(ephemeral string) bool {
			if !strings.HasPrefix(ephemeral, "_") {
				_, ephemeral, _ = strings.Cut(ephemeral, "_")
			} else {
				ephemeral = ephemeral[1:]
			}

			return ephemeral == bare || strings.HasPrefix(ephemeral, bare+"_")
		})
	}

	// check reports a registered resource or data source: one a function builds, named where it is registered, or a typed one, named by itself
	check := func(name string, pos token.Pos, value ast.Expr) {
		var fact fillsIn
		if call, isCall := ast.Unparen(value).(*ast.CallExpr); isCall {
			if fn := astx.CalledFunc(pass, call); fn == nil || !pass.ImportObjectFact(fn, &fact) {
				return
			}
			fact.Name = name
		} else {
			t := pass.TypesInfo.TypeOf(value)
			if ptr, isPtr := types.Unalias(t).(*types.Pointer); isPtr {
				t = ptr.Elem()
			}
			if named, isNamed := types.Unalias(t).(*types.Named); !isNamed || !pass.ImportObjectFact(named.Obj(), &fact) {
				return
			}
		}

		if fact.Name != "" && !covered(fact.Name) {
			pass.Reportf(pos, "%q keeps sensitive values Azure fills in, such as %q, in state - add an ephemeral resource named for it to read them", fact.Name, fact.Properties[0])
		}
	}

	for _, fn := range registered {
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			// "azurerm_thing": resourceThing(), in a map of them
			case *ast.KeyValueExpr:
				if tv := pass.TypesInfo.Types[n.Key].Value; tv != nil && tv.Kind() == constant.String {
					check(constant.StringVal(tv), n.Key.Pos(), n.Value)
				}

			// resources["azurerm_thing"] = resourceThing(), behind a feature flag
			case *ast.AssignStmt:
				if at, isIndex := n.Lhs[0].(*ast.IndexExpr); isIndex && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
					if tv := pass.TypesInfo.Types[at.Index].Value; tv != nil && tv.Kind() == constant.String {
						check(constant.StringVal(tv), at.Index.Pos(), n.Rhs[0])
					}
				}

			// ThingResource{}, in a list of them or appended to one
			case *ast.CompositeLit:
				if _, isSlice := types.Unalias(pass.TypesInfo.TypeOf(n)).Underlying().(*types.Slice); isSlice {
					for _, elt := range n.Elts {
						check("", elt.Pos(), elt)
					}

					return false
				}

			case *ast.CallExpr:
				if fun, isIdent := n.Fun.(*ast.Ident); isIdent && fun.Name == "append" {
					for _, arg := range n.Args[1:] {
						check("", arg.Pos(), arg)
					}

					return false
				}
			}

			return true
		})
	}

	return nil, nil
}
