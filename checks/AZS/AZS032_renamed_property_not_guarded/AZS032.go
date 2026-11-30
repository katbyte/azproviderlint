// Package AZS032 defines an analyzer that reports a renamed property that can be set together with its old name, or that shows a change when only one is set.
package AZS032

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/tf"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer checks the two names a renamed property has until the old one is removed: each must be Computed, or the one the user left out shows a
// change on every plan, and each must conflict with the other, or a config can set both to different values.
var Analyzer = &analysis.Analyzer{
	Name:     "AZS032",
	Doc:      "check that a renamed property and its old name each conflict with the other and are both computed",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZS/AZS032_renamed_property_not_guarded/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	// replaced is the one property a deprecation message says takes this one's place, and what the message goes on to say.
	replaced = regexp.MustCompile("(?:in favour of|renamed to) `([^`]+)`(.*)")

	// several is how a message goes on when more than one property takes its place, which is a split and not a rename.
	several = regexp.MustCompile("^(?:,| and| or) `")
)

// property is what a function says of one property, across every place it writes its schema.
type property struct {
	name               ast.Expr
	computed, unread   bool
	others             []string
	replacedBy, called string
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok || tf.InStateMigration(pass) {
		return nil, nil
	}

	text := func(e ast.Expr) (string, bool) {
		tv := pass.TypesInfo.Types[e]
		if e == nil || tv.Value == nil || tv.Value.Kind() != constant.String {
			return "", false
		}

		return constant.StringVal(tv.Value), true
	}

	// note reads one field into what is known of a property; another property is named by the last part of its path
	note := func(p *property, field string, value ast.Expr) {
		switch field {
		case "Computed":
			p.computed = p.computed || astx.IsTrueConstant(pass, value)

		case "ConflictsWith", "ExactlyOneOf":
			list, isList := ast.Unparen(value).(*ast.CompositeLit)
			if !isList {
				p.unread = true

				return
			}

			for _, elt := range list.Elts {
				path, isText := text(elt)
				p.unread = p.unread || !isText
				p.others = append(p.others, path[strings.LastIndex(path, ".")+1:])
			}

		case "Deprecated":
			if message, isText := text(value); isText {
				if m := replaced.FindStringSubmatch(message); len(m) == 3 && !several.MatchString(m[2]) {
					p.replacedBy = m[1][strings.LastIndex(m[1], ".")+1:]
				}
			}
		}
	}

	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl, isDecl := n.(*ast.FuncDecl)
		if !isDecl || decl.Body == nil {
			return
		}

		byName := map[string]*property{}
		var old []property
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			// a property's schema is written in a map of them, or added to one later
			var name, value ast.Expr
			switch n := n.(type) {
			case *ast.KeyValueExpr:
				name, value = n.Key, n.Value

			case *ast.AssignStmt:
				if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
					return true
				}

				switch to := n.Lhs[0].(type) {
				case *ast.IndexExpr:
					name, value = to.Index, n.Rhs[0]

				case *ast.SelectorExpr:
					// or one field of it is set after: args["scaling_enabled"].Computed = true
					at, isIndex := to.X.(*ast.IndexExpr)
					if !isIndex || pass.TypesInfo.TypeOf(at) == nil {
						return true
					}

					ptr, isPointer := types.Unalias(pass.TypesInfo.TypeOf(at)).(*types.Pointer)
					if !isPointer {
						return true
					}

					called, isText := text(at.Index)
					if named, isNamed := types.Unalias(ptr.Elem()).(*types.Named); !isText || !isNamed || named.Obj().Name() != "Schema" || byName[called] == nil {
						return true
					}

					note(byName[called], to.Sel.Name, n.Rhs[0])

					return true
				}
			}
			if value == nil {
				return true
			}

			if ref, isRef := value.(*ast.UnaryExpr); isRef {
				value = ref.X
			}

			lit, isLit := value.(*ast.CompositeLit)
			called, isText := text(name)
			if !isLit || !isText || !tf.IsSchemaHelperType(pass, lit, "Schema") {
				return true
			}

			own := property{name: name, called: called}
			for _, elt := range lit.Elts {
				if kv, isPair := elt.(*ast.KeyValueExpr); isPair {
					if field, isName := kv.Key.(*ast.Ident); isName {
						note(&own, field.Name, kv.Value)
					}
				}
			}

			if own.replacedBy != "" {
				old = append(old, own)
			}

			if all := byName[called]; all != nil {
				all.computed, all.unread, all.others = all.computed || own.computed, all.unread || own.unread, append(all.others, own.others...)
			} else {
				byName[called] = &own
			}

			return true
		})

		for _, was := range old {
			// what each of the two still has to say about the other
			lacks := func(p property, other string) string {
				var out []string
				if !p.computed {
					out = append(out, "be Computed")
				}
				if !p.unread && !slices.Contains(p.others, other) {
					out = append(out, "set ConflictsWith to `"+other+"`")
				}

				return strings.Join(out, " and ")
			}

			if missing := lacks(was, was.replacedBy); missing != "" {
				pass.Reportf(was.name.Pos(), "deprecated `%s` is replaced by `%s`, so until it is removed it must %s", was.called, was.replacedBy, missing)
			}

			if now := byName[was.replacedBy]; now != nil {
				if missing := lacks(*now, was.called); missing != "" {
					pass.Reportf(now.name.Pos(), "`%s` replaces `%s`, so until that is removed it must %s", now.called, was.called, missing)
				}
			}
		}
	})

	return nil, nil
}
