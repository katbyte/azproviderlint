// Package testconfig finds the Terraform a package's tests are written with and parses it, for the checks that look at what a test applies.
package testconfig

import (
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"golang.org/x/tools/go/analysis"

	"github.com/katbyte/azproviderlint/lib/astx"
)

// Analyzer parses every string of Terraform in a package's test files, so each check does not have to. A value filled in at run time, the %d or
// %s of a format string, is kept as a placeholder so the rest still parses, and a %s on a line of its own is followed to the same-package
// function that fills it. Nothing is run: what a condition, a loop or another package builds stays a placeholder.
var Analyzer = &analysis.Analyzer{
	Name:       "testconfig",
	Doc:        "parse the Terraform in a package's tests",
	Run:        run,
	ResultType: reflect.TypeFor[Configs](),
}

// Configs is every string of Terraform that parsed, in the order the files hold them.
type Configs []*Config

// Config is one string of Terraform from a test file, parsed.
type Config struct {
	Lit      *ast.BasicLit   // the Go string holding it
	Func     *ast.FuncDecl   // the function it was found in, nil outside one
	Body     *hclsyntax.Body // what it parsed to
	Src      []byte          // the text that was parsed: the string's own, with each placeholder outside quotes masked at the same length
	Verbs    []Verb          // the values filled in at run time, in the order they appear
	Includes []*Config       // the Terraform of each same-package function whose result is dropped in whole, at a %s on a line of its own

	text    string // the string's own text, before masking
	offsets []int  // where each byte of the text is in the Go source, counted from after the opening quote; nil when they are the same
}

// Verb is one value filled in at run time: a format verb such as %d or %[2]s.
type Verb struct {
	Start, End int      // where it is in the text
	Bare       bool     // outside any Terraform string or comment, where it stands for a whole value or block and is masked
	Line       bool     // bare and alone on its line, which is how a whole block or config is dropped in
	Arg        ast.Expr // the Go value that fills it, nil when that cannot be told

	index int // the argument number it names, as in %[2]s, 0 when it names none
}

// a line that opens a block, which is what tells Terraform from any other string
var blockStart = regexp.MustCompile(`(?m)^[ \t]*(?:(?:resource|data|ephemeral|provider|variable|output|module|action)[ \t]+"|(?:locals|terraform)[ \t]*\{)`)

// a format verb, with the flags, width, precision and argument number it may carry: %d, %q, %[2]s, %0.2f
var verb = regexp.MustCompile(`^%(?:\[(\d+)\])?[+\-#0]*\d*(?:\.\d+)?(?:\[(\d+)\])?[bcdeEfFgGoOpqstTUvxX]`)

func run(pass *analysis.Pass) (any, error) {
	var configs Configs
	byFunc := map[*types.Func][]*Config{}

	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}

		// the strings that are the format of a fmt.Sprintf, which is what says which Go value fills which verb
		formats := map[*ast.BasicLit]*ast.CallExpr{}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}

			if fn := astx.CalledFunc(pass, call); fn != nil && fn.FullName() == "fmt.Sprintf" {
				if lit, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit); ok {
					formats[lit] = call
				}
			}

			return true
		})

		for _, decl := range file.Decls {
			fd, _ := decl.(*ast.FuncDecl)

			ast.Inspect(decl, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}

				c := parse(lit)
				if c == nil {
					return true
				}

				c.Func = fd
				if call, ok := formats[lit]; ok {
					setArgs(c.Verbs, call.Args[1:])
				}

				configs = append(configs, c)
				if fd != nil {
					if fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func); ok {
						byFunc[fn] = append(byFunc[fn], c)
					}
				}

				return true
			})
		}
	}

	for _, c := range configs {
		for _, v := range c.Verbs {
			if !v.Line || v.Arg == nil {
				continue
			}

			if fn := filledBy(pass, c.Func, v.Arg); fn != nil {
				c.Includes = append(c.Includes, byFunc[fn]...)
			}
		}
	}

	return configs, nil
}

// parse returns the Terraform in a Go string, or nil when it holds none or what it holds does not parse.
func parse(lit *ast.BasicLit) *Config {
	text, offsets, ok := unquote(lit.Value)
	if !ok || !blockStart.MatchString(text) {
		return nil
	}

	src, verbs := mask(text)

	file, diags := hclsyntax.ParseConfig(src, "", hcl.InitialPos)
	if diags.HasErrors() {
		return nil
	}

	body, ok := file.Body.(*hclsyntax.Body)
	if !ok || len(body.Blocks) == 0 {
		return nil
	}

	return &Config{Lit: lit, Body: body, Src: src, Verbs: verbs, text: text, offsets: offsets}
}

// unquote returns the text of a Go string as written in source and, when the two differ byte for byte, where each byte of the text is in the
// source, counted from after the opening quote.
func unquote(source string) (text string, offsets []int, ok bool) {
	if len(source) < 2 {
		return "", nil, false
	}

	inner := source[1 : len(source)-1]

	if source[0] == '`' {
		if !strings.Contains(inner, "\r") {
			return inner, nil, true
		}

		// a raw string drops carriage returns
		var kept []byte
		for i := range len(inner) {
			if inner[i] != '\r' {
				kept = append(kept, inner[i])
				offsets = append(offsets, i)
			}
		}

		return string(kept), offsets, true
	}

	var decoded []byte
	for rest := inner; rest != ""; {
		r, multibyte, tail, err := strconv.UnquoteChar(rest, '"')
		if err != nil {
			return "", nil, false
		}

		at := len(inner) - len(rest)
		// an escape such as \xff is one byte, and anything else is the character it stands for
		before := len(decoded)
		if multibyte {
			decoded = utf8.AppendRune(decoded, r)
		} else {
			decoded = append(decoded, byte(r)) //nolint:gosec // G115: not multibyte, so it fits in a byte
		}

		for range len(decoded) - before {
			offsets = append(offsets, at)
		}

		rest = tail
	}

	return string(decoded), offsets, true
}

// mask finds the format verbs in a string of Terraform and returns the text with each one outside a string or comment replaced by something
// of the same length that parses: a comment when it is alone on its line, a name when it is a value. Nothing moves, so a place in the parsed
// text is the same place in the Go string.
func mask(text string) ([]byte, []Verb) {
	const (
		code = iota
		quoted
		lineComment
		blockComment
		heredoc
	)

	// what the scan is inside. the ${ } of a string is code again, and ends at the brace that closes it
	type frame struct {
		mode   int
		braces int
		marker string
	}

	src := []byte(text)
	stack := []frame{{mode: code}}
	var verbs []Verb

	for i := 0; i < len(src); i++ {
		top := &stack[len(stack)-1]
		ch := src[i]
		next := byte(0)
		if i+1 < len(src) {
			next = src[i+1]
		}

		if ch == '%' && next == '%' {
			i++
			continue
		}

		if ch == '%' {
			if m := verb.FindSubmatch(src[i:]); m != nil {
				index, _ := strconv.Atoi(string(m[1]) + string(m[2]))
				verbs = append(verbs, Verb{Start: i, End: i + len(m[0]), Bare: top.mode == code, index: index})
				i += len(m[0]) - 1

				continue
			}
		}

		switch top.mode {
		case quoted:
			switch {
			case ch == '\\':
				i++
			case ch == '"':
				stack = stack[:len(stack)-1]
			case (ch == '$' || ch == '%') && next == '{' && (i == 0 || src[i-1] != ch):
				stack = append(stack, frame{mode: code, braces: 1})
				i++
			}

		case lineComment:
			if ch == '\n' {
				stack = stack[:len(stack)-1]
			}

		case blockComment:
			if ch == '*' && next == '/' {
				stack = stack[:len(stack)-1]
				i++
			}

		case heredoc:
			// ends at a line holding the marker alone
			if ch != '\n' {
				break
			}

			line, _, _ := strings.Cut(text[i+1:], "\n")
			if strings.TrimSpace(line) == top.marker {
				i += len(line)
				stack = stack[:len(stack)-1]
			}

		default:
			switch {
			case ch == '"':
				stack = append(stack, frame{mode: quoted})
			case ch == '#', ch == '/' && next == '/':
				stack = append(stack, frame{mode: lineComment})
			case ch == '/' && next == '*':
				stack = append(stack, frame{mode: blockComment})
				i++
			case ch == '<' && next == '<':
				line, _, _ := strings.Cut(text[i+2:], "\n")
				if marker := strings.TrimSpace(strings.TrimPrefix(line, "-")); marker != "" {
					stack = append(stack, frame{mode: heredoc, marker: marker})
					i += 1 + len(line)
				}
			case ch == '{':
				top.braces++
			case ch == '}' && len(stack) > 1:
				top.braces--
				if top.braces == 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}

	for i := range verbs {
		v := &verbs[i]
		if !v.Bare {
			continue
		}

		// alone on its line, counting any other verbs there as nothing
		start := strings.LastIndexByte(text[:v.Start], '\n') + 1
		end := len(text)
		if n := strings.IndexByte(text[v.End:], '\n'); n >= 0 {
			end = v.End + n
		}

		rest := []byte(text[start:end])
		for _, other := range verbs {
			if other.Bare && other.Start >= start && other.End <= end {
				for j := other.Start; j < other.End; j++ {
					rest[j-start] = ' '
				}
			}
		}

		v.Line = strings.TrimSpace(string(rest)) == ""
	}

	for _, v := range verbs {
		switch {
		case !v.Bare:
		case v.Line:
			// the first on a line makes the rest of the line a comment
			src[v.Start] = '#'
		default:
			src[v.Start] = '_'
			for j := v.Start + 1; j < v.End; j++ {
				if ch := src[j]; (ch < '0' || ch > '9') && (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') {
					src[j] = '_'
				}
			}
		}
	}

	return src, verbs
}

// setArgs gives each verb the Go value that fills it, the way fmt counts them: one after the other, and from n on after a %[n].
func setArgs(verbs []Verb, args []ast.Expr) {
	next := 0
	for i := range verbs {
		if verbs[i].index > 0 {
			next = verbs[i].index - 1
		}

		if next < len(args) {
			verbs[i].Arg = args[next]
		}

		next++
	}
}

// filledBy returns the same-package function whose result arg is: a call to it, or a local variable set from one in the function arg is in.
func filledBy(pass *analysis.Pass, in *ast.FuncDecl, arg ast.Expr) *types.Func {
	arg = ast.Unparen(arg)

	if id, ok := arg.(*ast.Ident); ok && in != nil {
		obj := pass.TypesInfo.Uses[id]
		ast.Inspect(in.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != len(assign.Rhs) {
				return true
			}

			for i, lhs := range assign.Lhs {
				if name, ok := lhs.(*ast.Ident); ok && obj != nil && pass.TypesInfo.Defs[name] == obj {
					arg = ast.Unparen(assign.Rhs[i])
				}
			}

			return true
		})
	}

	call, ok := arg.(*ast.CallExpr)
	if !ok {
		return nil
	}

	if fn := astx.CalledFunc(pass, call); fn != nil && fn.Pkg() == pass.Pkg {
		return fn.Origin()
	}

	return nil
}

// Pos returns where a byte of the parsed text is in the Go file.
func (c *Config) Pos(offset int) token.Pos {
	if c.offsets != nil {
		switch {
		case offset < len(c.offsets):
			offset = c.offsets[offset]
		case len(c.offsets) > 0:
			offset = c.offsets[len(c.offsets)-1] + 1
		}
	}

	return c.Lit.Pos() + 1 + token.Pos(offset)
}

// Edit returns the edit that replaces a range of the parsed text. ok is false when the Go string is not a raw one holding the text byte for
// byte, or the new text could not go in one, since then the edit would need escaping.
func (c *Config) Edit(r hcl.Range, text string) (analysis.TextEdit, bool) {
	if c.offsets != nil || c.Lit.Value[0] != '`' || strings.ContainsAny(text, "`\r") {
		return analysis.TextEdit{}, false
	}

	return analysis.TextEdit{Pos: c.Pos(r.Start.Byte), End: c.Pos(r.End.Byte), NewText: []byte(text)}, true
}

// Text returns a range of the config as it was written, placeholders and all.
func (c *Config) Text(r hcl.Range) string {
	return c.text[r.Start.Byte:r.End.Byte]
}

// Unknown reports whether a range of the parsed text holds a value filled in at run time, so what it says is not the whole story.
func (c *Config) Unknown(r hcl.Range) bool {
	for _, v := range c.Verbs {
		if v.Start < r.End.Byte && v.End > r.Start.Byte {
			return true
		}
	}

	return false
}

// String returns the value of a plain quoted string: one with nothing worked out or filled in at run time inside it.
func (c *Config) String(expr hclsyntax.Expression) (string, bool) {
	tmpl, ok := expr.(*hclsyntax.TemplateExpr)
	if !ok || len(tmpl.Parts) > 1 || c.Unknown(tmpl.Range()) {
		return "", false
	}

	if len(tmpl.Parts) == 0 {
		return "", true
	}

	lit, ok := tmpl.Parts[0].(*hclsyntax.LiteralValueExpr)
	if !ok || lit.Val.IsNull() || lit.Val.Type() != cty.String {
		return "", false
	}

	return lit.Val.AsString(), true
}

// Blocks returns every block of the config, the ones inside other blocks included.
func (c *Config) Blocks() iter.Seq[*hclsyntax.Block] {
	return func(yield func(*hclsyntax.Block) bool) {
		var walk func(body *hclsyntax.Body) bool
		walk = func(body *hclsyntax.Body) bool {
			for _, block := range body.Blocks {
				if !yield(block) || !walk(block.Body) {
					return false
				}
			}

			return true
		}

		walk(c.Body)
	}
}

// Full returns the config and every config it includes, at any depth, each once: close to what the test applies, without running it.
func (c *Config) Full() []*Config {
	seen := map[*Config]bool{}
	var all []*Config

	var add func(c *Config)
	add = func(c *Config) {
		if seen[c] {
			return
		}

		seen[c] = true
		all = append(all, c)
		for _, inc := range c.Includes {
			add(inc)
		}
	}

	add(c)

	return all
}

// Ignored reports whether a rule is turned off for the whole config, given the lines its ignore comments cover. No comment can go inside a
// string that runs over many lines, so one on the line above where the string starts counts for everything in it.
func (c *Config) Ignored(pass *analysis.Pass, lines map[string]map[int]bool) bool {
	pos := pass.Fset.Position(c.Lit.Pos())

	return lines[pos.Filename][pos.Line]
}
