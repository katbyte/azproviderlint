// Package AZT006 defines an analyzer that reports update tests that do not apply two
// different configs.
package AZT006

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/astx"
	"github.com/katbyte/azproviderlint/lib/testconfig"
)

// Analyzer checks that a test named for an update step applies at least two different
// configs. An update test with one config, or the same config twice, only proves the
// resource can be created, and the update path it is named for is never run.
var Analyzer = &analysis.Analyzer{
	Name:     "AZT006",
	Doc:      "check that update tests apply two different configs",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZT/AZT006_update_test_single_config/README.md",
	Requires: []*analysis.Analyzer{testconfig.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	// what each config function says, where that can be read: it holds one string of Terraform and nothing that picks between two. Two
	// functions that say the same thing are one config, whatever they are called.
	says := map[*types.Func]string{}
	held := map[*ast.FuncDecl][]*testconfig.Config{}
	configs, _ := pass.ResultOf[testconfig.Analyzer].(testconfig.Configs)
	for _, c := range configs {
		if c.Func != nil {
			held[c.Func] = append(held[c.Func], c)
		}
	}

	for fd, in := range held {
		fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !ok || len(in) != 1 {
			continue
		}

		picks := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.ForStmt, *ast.RangeStmt:
				picks = true
			}

			return !picks
		})
		if picks {
			continue
		}

		// the text, and the Go value that fills each placeholder in it
		parts := []string{in[0].Lit.Value}
		for _, v := range in[0].Verbs {
			if v.Arg != nil {
				parts = append(parts, types.ExprString(v.Arg))
			}
		}

		says[fn] = strings.Join(parts, "\x00")
	}

	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Recv != nil || !isUpdateTest(fd.Name.Name) {
				continue
			}

			// the configs the test applies, as written and by what they say: Config keys of TestStep literals
			var applied []string
			distinct := map[string]bool{}
			different := map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				cl, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}

				named, ok := types.Unalias(pass.TypesInfo.TypeOf(cl)).(*types.Named)
				if !ok || named.Obj().Name() != "TestStep" {
					return true
				}

				for _, elt := range cl.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Config" {
						text := types.ExprString(kv.Value)
						applied = append(applied, text)
						distinct[text] = true

						// a call to a function whose Terraform can be read: what it says, and what it is called on and with
						said := text
						if call, ok := ast.Unparen(kv.Value).(*ast.CallExpr); ok {
							if fn := astx.CalledFunc(pass, call); fn != nil && says[fn.Origin()] != "" {
								parts := []string{says[fn.Origin()]}
								if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
									parts = append(parts, types.ExprString(sel.X))
								}
								for _, arg := range call.Args {
									parts = append(parts, types.ExprString(arg))
								}

								said = strings.Join(parts, "\x00")
							}
						}

						different[said] = true
					}
				}

				return true
			})

			// no steps here: the test delegates to a helper, which is checked on its own
			switch {
			case len(applied) == 0 || len(different) >= 2:
			case len(applied) == 1:
				pass.Reportf(fd.Name.Pos(), "%s applies only one config, an update test needs a second, different config to apply", fd.Name.Name)
			case len(distinct) == 1:
				pass.Reportf(fd.Name.Pos(), "%s applies the same config every time, an update test needs a second, different config to apply", fd.Name.Name)
			default:
				pass.Reportf(fd.Name.Pos(), "%s applies configs that say the same thing, an update test needs a second, different config to apply", fd.Name.Name)
			}
		}
	}

	return nil, nil
}

// isUpdateTest reports whether a test name is for an update step: a segment after the first
// underscore that starts with update, as in TestAccThing_update, TestAccThing_updateSku and
// testAccThing_list_update, but not TestAccThing_autoUpdate.
func isUpdateTest(name string) bool {
	_, rest, ok := strings.Cut(name, "_")
	if !ok || (!strings.HasPrefix(name, "TestAcc") && !strings.HasPrefix(name, "testAcc")) {
		return false
	}
	for seg := range strings.SplitSeq(rest, "_") {
		if strings.HasPrefix(strings.ToLower(seg), "update") {
			return true
		}
	}
	return false
}
