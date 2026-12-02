// Package AZG016 defines an analyzer that reports an error put into a message where it can be nil, so the message would end in <nil>.
package AZG016

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/cfg"

	"github.com/katbyte/azproviderlint/lib/astx"
)

// Analyzer reports an error handed to a function that prints it, at a place where an earlier check found it nil.
var Analyzer = &analysis.Analyzer{
	Name:     "AZG016",
	Doc:      "check for an error that is printed where it can be nil",
	URL:      "https://github.com/katbyte/azproviderlint/blob/main/checks/AZG/AZG016_nil_error_printed/README.md",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	// one verb of a format string, or the %% that prints a percent sign
	verb = regexp.MustCompile(`%[^a-zA-Z%]*[a-zA-Z%]`)

	// calls that end the function or the test, so nothing after them runs
	stops = map[string]bool{"Exit": true, "FailNow": true, "Fatal": true, "Fatalf": true, "Fatalln": true, "Goexit": true, "Panic": true, "Panicf": true, "Panicln": true, "Skip": true, "SkipNow": true, "Skipf": true}
)

// use is one place an error that can be nil is handed to a function that prints it.
type use struct {
	call  *ast.CallExpr
	arg   int
	id    *ast.Ident
	v     *types.Var
	calls bool // printed as err.Error(), which crashes on nil
}

// split is an `if err != nil || ...` whose body prints err, and the uses its one fix has to reword.
type split struct {
	stmt   *ast.IfStmt
	check  ast.Expr   // the err != nil
	others []ast.Expr // what else it checks
	nested bool       // it is the else of another if
	uses   []use
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	errorType := types.Universe.Lookup("error").Type()

	// the error variable an expression compares with nil, and whether it asks for nil (==) or for an error (!=)
	tested := func(e ast.Expr) (*types.Var, token.Token) {
		cmp, isBinary := ast.Unparen(e).(*ast.BinaryExpr)
		if !isBinary || (cmp.Op != token.EQL && cmp.Op != token.NEQ) {
			return nil, 0
		}

		side := cmp.X
		if astx.IsNilValue(pass, cmp.X) {
			side = cmp.Y
		} else if !astx.IsNilValue(pass, cmp.Y) {
			return nil, 0
		}

		id, _ := ast.Unparen(side).(*ast.Ident)
		if id == nil {
			return nil, 0
		}

		v, _ := pass.TypesInfo.Uses[id].(*types.Var)
		if v == nil || !types.Identical(v.Type(), errorType) {
			return nil, 0
		}

		return v, cmp.Op
	}

	// "`a`, `b` or `c`"
	list := func(names []string) string {
		if len(names) == 1 {
			return names[0]
		}

		return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
	}

	// what the conditions found missing, in the words the provider uses: "`model` or `properties` was nil". Empty when one checks anything else.
	reason := func(conds []ast.Expr) string {
		var missing, blank []string
		known := true

		var read func(e ast.Expr)
		read = func(e ast.Expr) {
			cmp, _ := ast.Unparen(e).(*ast.BinaryExpr)
			if cmp == nil || (cmp.Op != token.LOR && cmp.Op != token.EQL) {
				known = false
				return
			}

			if cmp.Op == token.LOR {
				read(cmp.X)
				read(cmp.Y)
				return
			}

			names := &blank
			subject := ast.Unparen(cmp.X)
			counted, _ := subject.(*ast.CallExpr)
			value := pass.TypesInfo.Types[cmp.Y].Value

			switch {
			case astx.IsNilValue(pass, cmp.Y):
				names = &missing
			case value != nil && value.ExactString() == `""`:
			case value != nil && value.ExactString() == "0" && counted != nil && astx.IsUseOf(pass, counted.Fun, types.Universe.Lookup("len")):
			default:
				known = false
				return
			}

			// *x, (x) and f(x) are all about x
			for {
				switch inner := subject.(type) {
				case *ast.StarExpr:
					subject = ast.Unparen(inner.X)
					continue
				case *ast.CallExpr:
					if len(inner.Args) == 1 {
						subject = ast.Unparen(inner.Args[0])
						continue
					}
				}

				break
			}

			var name string
			switch named := subject.(type) {
			case *ast.Ident:
				name = named.Name
			case *ast.SelectorExpr:
				name = named.Sel.Name
			default:
				known = false
				return
			}

			// as the API spells it: Model is model, HSMUri is hsmUri, ID is id
			capitals := strings.IndexFunc(name, func(r rune) bool { return !unicode.IsUpper(r) })
			switch {
			case capitals < 0:
				name = strings.ToLower(name)
			case capitals > 1:
				name = strings.ToLower(name[:capitals-1]) + name[capitals-1:]
			default:
				name = strings.ToLower(name[:capitals]) + name[capitals:]
			}

			if name = "`" + name + "`"; !slices.Contains(*names, name) {
				*names = append(*names, name)
			}
		}

		for _, cond := range conds {
			read(cond)
		}

		if !known {
			return ""
		}

		if len(missing) > 0 && slices.Equal(missing, blank) {
			return list(missing) + " was nil or empty"
		}

		var parts []string
		if len(missing) > 0 {
			parts = append(parts, list(missing)+" was nil")
		}
		if len(blank) > 0 {
			parts = append(parts, list(blank)+" was empty")
		}

		if len(missing) > 1 || len(blank) > 1 {
			return strings.Join(parts, ", or ")
		}

		return strings.Join(parts, " or ")
	}

	// the edits that take the error out of a message and end it with why instead; none when the message is not one it can reword
	reword := func(u use, why string) []analysis.TextEdit {
		sig, _ := pass.TypesInfo.TypeOf(u.call.Fun).(*types.Signature)
		if sig == nil || sig.Params().Len() < 2 {
			return nil
		}

		rest := sig.Params().Len() - 1
		format, _ := u.call.Args[rest-1].(*ast.BasicLit)
		if format == nil || format.Kind != token.STRING || format.Value[0] != '"' {
			return nil
		}

		var verbs [][]int
		for _, at := range verb.FindAllStringIndex(format.Value, -1) {
			if said := format.Value[at[0]:at[1]]; said != "%%" {
				// a width or a position given as an argument changes which verb prints which argument
				if strings.ContainsAny(said, "*[") {
					return nil
				}

				verbs = append(verbs, at)
			}
		}

		// only a message that ends with the error reads well with the reason in its place
		if len(verbs) != len(u.call.Args)-rest || verbs[u.arg-rest][1] != len(format.Value)-1 {
			return nil
		}

		message := format.Value[:verbs[u.arg-rest][0]] + why + `"`
		edits := []analysis.TextEdit{{Pos: u.call.Args[u.arg-1].End(), End: u.call.Args[u.arg].End()}}

		// with nothing left to format it is a plain errors.New, where the name errors is free to use
		called := astx.CalledFunc(pass, u.call)
		file := astx.EnclosingFile(pass, u.call.Pos())
		if len(verbs) == 1 && called != nil && called.FullName() == "fmt.Errorf" && file != nil {
			name, imported := "errors", false
			for _, spec := range file.Imports {
				if spec.Path.Value != `"errors"` {
					continue
				}

				imported = true
				if spec.Name != nil {
					name = spec.Name.Name
				}
			}

			_, taken := pass.Pkg.Scope().Innermost(u.call.Pos()).LookupParent(name, u.call.Pos())
			pkg, _ := taken.(*types.PkgName)

			if (imported && pkg != nil && pkg.Imported().Path() == "errors") || (!imported && taken == nil) {
				message = strings.ReplaceAll(message, "%%", "%")
				edits = append(edits, analysis.TextEdit{Pos: u.call.Fun.Pos(), End: u.call.Fun.End(), NewText: []byte(name + ".New")})
			}

			// the import goes in A-Z order among the standard library ones, which come first
			if !imported && taken == nil {
				for _, decl := range file.Decls {
					gen, isGen := decl.(*ast.GenDecl)
					if !isGen || gen.Tok != token.IMPORT {
						continue
					}

					add := analysis.TextEdit{Pos: gen.Pos(), End: gen.Pos(), NewText: []byte("import \"errors\"\n")}
					if gen.Lparen.IsValid() {
						add = analysis.TextEdit{Pos: gen.Specs[0].Pos(), End: gen.Specs[0].Pos(), NewText: []byte("\"errors\"\n\n\t")}

						for _, spec := range gen.Specs {
							imp, isImport := spec.(*ast.ImportSpec)
							if !isImport || strings.Contains(strings.SplitN(strings.Trim(imp.Path.Value, `"`), "/", 2)[0], ".") {
								break
							}

							if imp.Path.Value > `"errors"` {
								add = analysis.TextEdit{Pos: imp.Pos(), End: imp.Pos(), NewText: []byte("\"errors\"\n\t")}
								break
							}

							end := imp.End()
							if imp.Comment != nil {
								end = imp.Comment.End()
							}
							add = analysis.TextEdit{Pos: end, End: end, NewText: []byte("\n\t\"errors\"")}
						}
					}

					edits = append(edits, add)
					break
				}
			}
		}

		return append(edits, analysis.TextEdit{Pos: format.Pos(), End: format.End(), NewText: []byte(message)})
	}

	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch fn := n.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		}
		if body == nil {
			return
		}

		// the errors this function compares with nil, each given a bit; ones changed behind its back are left out, as a check on them says little
		followed := map[*types.Var]uint64{}
		conds := map[ast.Expr]bool{}
		var hidden []*types.Var
		var inner []*ast.FuncLit

		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				inner = append(inner, n)
				return false
			case *ast.IfStmt:
				conds[n.Cond] = true
			case *ast.ForStmt:
				if n.Cond != nil {
					conds[n.Cond] = true
				}
			case *ast.SwitchStmt:
				if n.Tag != nil {
					break
				}

				for _, clause := range n.Body.List {
					if when, isCase := clause.(*ast.CaseClause); isCase {
						for _, cond := range when.List {
							conds[cond] = true
						}
					}
				}
			case *ast.UnaryExpr:
				if id, isIdent := ast.Unparen(n.X).(*ast.Ident); isIdent && n.Op == token.AND {
					if v, isVar := pass.TypesInfo.Uses[id].(*types.Var); isVar {
						hidden = append(hidden, v)
					}
				}
			case *ast.BinaryExpr:
				if v, _ := tested(n); v != nil && followed[v] == 0 && len(followed) < 64 {
					followed[v] = 1 << len(followed)
				}
			}

			return true
		})

		for _, lit := range inner {
			ast.Inspect(lit.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.AssignStmt:
					for _, lhs := range n.Lhs {
						if id, isIdent := lhs.(*ast.Ident); isIdent {
							if v, isVar := pass.TypesInfo.Uses[id].(*types.Var); isVar {
								hidden = append(hidden, v)
							}
						}
					}
				case *ast.UnaryExpr:
					if id, isIdent := ast.Unparen(n.X).(*ast.Ident); isIdent && n.Op == token.AND {
						if v, isVar := pass.TypesInfo.Uses[id].(*types.Var); isVar {
							hidden = append(hidden, v)
						}
					}
				}

				return true
			})
		}

		for _, v := range hidden {
			delete(followed, v)
		}
		if len(followed) == 0 {
			return
		}

		var found []use
		final := false

		// records each followed error that is nil where a call prints it
		reads := func(n ast.Node, nils uint64) {
			ast.Inspect(n, func(n ast.Node) bool {
				if _, isLit := n.(*ast.FuncLit); isLit {
					return false
				}

				call, isCall := n.(*ast.CallExpr)
				if !isCall || call.Ellipsis.IsValid() {
					return true
				}

				// a function that prints what it is given takes any number of values of any type
				sig, _ := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
				if sig == nil || !sig.Variadic() {
					return true
				}

				rest := sig.Params().Len() - 1
				values, _ := sig.Params().At(rest).Type().(*types.Slice)
				if values == nil {
					return true
				}

				if empty, _ := values.Elem().Underlying().(*types.Interface); empty == nil || !empty.Empty() {
					return true
				}

				for i := rest; i < len(call.Args); i++ {
					arg, calls := ast.Unparen(call.Args[i]), false
					if said, isCall := arg.(*ast.CallExpr); isCall && len(said.Args) == 0 {
						if sel, isSel := said.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Error" {
							arg, calls = ast.Unparen(sel.X), true
						}
					}

					id, _ := arg.(*ast.Ident)
					if id == nil {
						continue
					}

					v, _ := pass.TypesInfo.Uses[id].(*types.Var)
					if bit := followed[v]; nils&bit != 0 {
						found = append(found, use{call: call, arg: i, id: id, v: v, calls: calls})
					}
				}

				return true
			})
		}

		// which errors are nil when a condition holds, and when it does not
		var branch func(e ast.Expr, nils uint64) (uint64, uint64)
		branch = func(e ast.Expr, nils uint64) (uint64, uint64) {
			switch e := ast.Unparen(e).(type) {
			case *ast.UnaryExpr:
				if e.Op == token.NOT {
					no, yes := branch(e.X, nils)
					return yes, no
				}
			case *ast.BinaryExpr:
				if e.Op == token.LAND {
					yes, no := branch(e.X, nils)
					both, second := branch(e.Y, yes)
					return both, no | second
				}

				if e.Op == token.LOR {
					yes, no := branch(e.X, nils)
					second, neither := branch(e.Y, no)
					return yes | second, neither
				}

				if v, op := tested(e); v != nil {
					if op == token.EQL {
						return nils | followed[v], nils &^ followed[v]
					}

					return nils &^ followed[v], nils | followed[v]
				}
			}

			if final {
				reads(e, nils)
			}

			return nils, nils
		}

		// follow every path through the function until nothing new is learnt, then once more to report
		graph := cfg.New(body, func(call *ast.CallExpr) bool {
			switch fun := ast.Unparen(call.Fun).(type) {
			case *ast.Ident:
				return fun.Name != "panic"
			case *ast.SelectorExpr:
				return !stops[fun.Sel.Name]
			}

			return true
		})
		entering := make([]uint64, len(graph.Blocks))

		for {
			changed := false

			for _, block := range graph.Blocks {
				if !block.Live {
					continue
				}

				nils := entering[block.Index]
				nodes := block.Nodes

				var cond ast.Expr
				if len(block.Succs) == 2 && len(nodes) > 0 {
					if last, isExpr := nodes[len(nodes)-1].(ast.Expr); isExpr && conds[last] {
						cond, nodes = last, nodes[:len(nodes)-1]
					}
				}

				for _, node := range nodes {
					if final {
						reads(node, nils)
					}

					// a value given to the error, here or as a loop's variable, is one nobody has checked yet
					if id, isIdent := node.(*ast.Ident); isIdent {
						v, _ := pass.TypesInfo.ObjectOf(id).(*types.Var)
						nils &^= followed[v]
					}

					ast.Inspect(node, func(n ast.Node) bool {
						var names []ast.Expr
						switch n := n.(type) {
						case *ast.FuncLit:
							return false
						case *ast.AssignStmt:
							names = n.Lhs
						case *ast.ValueSpec:
							for _, name := range n.Names {
								names = append(names, name)
							}
						}

						for _, name := range names {
							if id, isIdent := name.(*ast.Ident); isIdent {
								v, _ := pass.TypesInfo.ObjectOf(id).(*types.Var)
								nils &^= followed[v]
							}
						}

						return true
					})
				}

				outs := []uint64{nils, nils}
				if cond != nil {
					outs[0], outs[1] = branch(cond, nils)
				}

				for i, next := range block.Succs {
					if entering[next.Index]|outs[i] != entering[next.Index] {
						entering[next.Index] |= outs[i]
						changed = true
					}
				}
			}

			if final {
				break
			}
			final = !changed
		}

		if len(found) == 0 {
			return
		}

		slices.SortFunc(found, func(a, b use) int { return int(a.id.Pos() - b.id.Pos()) })

		file := astx.EnclosingFile(pass, body.Pos())
		tf := pass.Fset.File(body.Pos())
		content, err := pass.ReadFile(tf.Name())
		if file == nil || err != nil {
			return
		}

		// an `if err != nil || ...` gets one fix for everything it prints; any other use gets its own
		var splits []*split
		fixes := map[*ast.Ident][]analysis.SuggestedFix{}
		meant := map[*ast.Ident]bool{}

		for _, u := range found {
			path, _ := astutil.PathEnclosingInterval(file, u.call.Pos(), u.call.End())

			var nearest *ast.IfStmt
			var part *split
			for i, node := range path {
				stmt, isIf := node.(*ast.IfStmt)
				if _, isLit := node.(*ast.FuncLit); isLit {
					break
				}
				if !isIf || u.call.Pos() < stmt.Body.Pos() || u.call.End() > stmt.Body.End() {
					continue
				}

				// under an if that asks for err == nil the nil is meant: "expected an error, got <nil>"
				ast.Inspect(stmt.Cond, func(n ast.Node) bool {
					if cmp, isBinary := n.(*ast.BinaryExpr); isBinary {
						if v, op := tested(cmp); v == u.v && op == token.EQL {
							meant[u.id] = true
						}
					}

					return true
				})

				if nearest == nil {
					nearest = stmt
				}

				// err != nil comes first, then one or more || with what else is checked
				var others []ast.Expr
				first := stmt.Cond
				for {
					or, isOr := first.(*ast.BinaryExpr)
					if !isOr || or.Op != token.LOR {
						break
					}

					others = append([]ast.Expr{or.Y}, others...)
					first = or.X
				}

				if v, op := tested(first); v != u.v || op != token.NEQ || len(others) == 0 {
					continue
				}

				outer, _ := path[i+1].(*ast.IfStmt)
				part = &split{stmt: stmt, check: first, others: others, nested: outer != nil && outer.Else == stmt}
				break
			}

			if meant[u.id] {
				continue
			}

			if part != nil {
				at := slices.IndexFunc(splits, func(s *split) bool { return s.stmt == part.stmt })
				if at < 0 {
					splits = append(splits, part)
					at = len(splits) - 1
				}

				splits[at].uses = append(splits[at].uses, u)
				continue
			}

			if nearest == nil {
				continue
			}

			// checked one error and printed another
			if other, op := tested(nearest.Cond); other != nil && other != u.v && op == token.NEQ && astx.UseCount(pass, nearest.Body, other) == 0 {
				fixes[u.id] = []analysis.SuggestedFix{{Message: "Print " + other.Name(), TextEdits: []analysis.TextEdit{{Pos: u.id.Pos(), End: u.id.End(), NewText: []byte(other.Name())}}}}
				continue
			}

			// a check on the error itself gives no reason to print in its place
			if why := reason([]ast.Expr{nearest.Cond}); why != "" && astx.UseCount(pass, nearest.Cond, u.v) == 0 {
				if edits := reword(u, why); edits != nil {
					fixes[u.id] = []analysis.SuggestedFix{{Message: "Say what was missing", TextEdits: edits}}
				}
			}
		}

		for _, part := range splits {
			why := reason(part.others)

			// the second half is the body again, with each message saying what was missing in place of the error
			var inside, outside []analysis.TextEdit
			for _, u := range part.uses {
				edits := reword(u, why)
				if why == "" || edits == nil {
					inside = nil
					break
				}

				for _, edit := range edits {
					if edit.Pos < part.stmt.Body.Pos() {
						outside = []analysis.TextEdit{edit}
						continue
					}

					inside = append(inside, edit)
				}
			}
			if inside == nil {
				continue
			}

			slices.SortFunc(inside, func(a, b analysis.TextEdit) int { return int(b.Pos - a.Pos) })

			again := string(content[tf.Offset(part.stmt.Body.Pos()):tf.Offset(part.stmt.Body.End())])
			for _, edit := range inside {
				again = again[:edit.Pos-part.stmt.Body.Pos()] + string(edit.NewText) + again[edit.End-part.stmt.Body.Pos():]
			}

			// two ifs when the first always leaves; otherwise an else if, so the second half cannot run after the first
			leaves := false
			if list := part.stmt.Body.List; len(list) > 0 {
				switch last := list[len(list)-1].(type) {
				case *ast.ReturnStmt:
					leaves = true
				case *ast.BranchStmt:
					leaves = last.Tok != token.FALLTHROUGH
				}
			}

			glue := " else "
			if leaves && part.stmt.Init == nil && part.stmt.Else == nil && !part.nested {
				glue = "\n\n" + string(content[tf.Offset(tf.LineStart(tf.Line(part.stmt.Pos()))):tf.Offset(part.stmt.Pos())])
			}

			second := glue + "if " + string(content[tf.Offset(part.others[0].Pos()):tf.Offset(part.stmt.Cond.End())]) + " " + again
			edits := []analysis.TextEdit{{Pos: part.check.End(), End: part.stmt.Cond.End()}, {Pos: part.stmt.Body.End(), End: part.stmt.Body.End(), NewText: []byte(second)}}
			fixes[part.uses[0].id] = []analysis.SuggestedFix{{Message: "Check the error on its own", TextEdits: append(outside, edits...)}}
		}

		for _, u := range found {
			if meant[u.id] {
				continue
			}

			message := u.v.Name() + " can be nil here, so the message would end in <nil>"
			if u.calls {
				message = u.v.Name() + " can be nil here, and calling Error on it would crash"
			}

			pass.Report(analysis.Diagnostic{Pos: u.id.Pos(), End: u.id.End(), Message: message, SuggestedFixes: fixes[u.id]})
		}
	})

	return nil, nil
}
