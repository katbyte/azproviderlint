package testconfig

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestMask(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, in, want, bare string }{
		{"a line of its own becomes a comment", "%s\n\nresource \"a\" \"b\" {}", "#s\n\nresource \"a\" \"b\" {}", "%s"},
		{"a value becomes a name", "enabled = %t", "enabled = _t", "%t"},
		{"an argument number is kept in length", "count = %[2]d", "count = __2_d", "%[2]d"},
		{"inside a string it is left alone", `name = "acctest-%d"`, `name = "acctest-%d"`, ""},
		{"inside the code of a string it is a value again", `name = "${upper(%s)}-%d"`, `name = "${upper(_s)}-%d"`, "%s"},
		{"inside a comment it is left alone", "# was %s\nfoo = 1 // %d\n/* %t */", "# was %s\nfoo = 1 // %d\n/* %t */", ""},
		{"inside a heredoc it is left alone", "body = <<EOT\n%s\nEOT\nx = %d", "body = <<EOT\n%s\nEOT\nx = _d", "%d"},
		{"two on a line of their own", "  %s %s\n", "  #s #s\n", "%s,%s"},
		{"a doubled percent is no verb", `x = 5 %% 2`, `x = 5 %% 2`, ""},
		{"a list item on its own line", "ids = [\n  %s\n]", "ids = [\n  #s\n]", "%s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			src, verbs := mask(tc.in)
			if string(src) != tc.want {
				t.Errorf("masked text is %q, want %q", src, tc.want)
			}

			var bare []string
			for _, v := range verbs {
				if v.Bare {
					bare = append(bare, tc.in[v.Start:v.End])
				}
			}

			if got := strings.Join(bare, ","); got != tc.bare {
				t.Errorf("bare verbs are %q, want %q", got, tc.bare)
			}
		})
	}
}

func TestUnquote(t *testing.T) {
	t.Parallel()

	text, offsets, ok := unquote(`"a\n\"b\""`)
	if !ok || text != "a\n\"b\"" {
		t.Fatalf("text is %q, ok %v", text, ok)
	}

	// each byte of the text points at where its escape starts in the source
	if got := fmt.Sprint(offsets); got != "[0 1 3 5 6]" {
		t.Errorf("offsets are %s", got)
	}

	if _, offsets, _ := unquote("`a\nb`"); offsets != nil {
		t.Errorf("a raw string needs no offsets, got %v", offsets)
	}
}

// reports each config where its string starts, and each top-level block where its type is, to show both land on the right line
var describe = &analysis.Analyzer{
	Name:     "describe",
	Doc:      "describe the configs found",
	Requires: []*analysis.Analyzer{Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		configs, _ := pass.ResultOf[Analyzer].(Configs)
		for _, c := range configs {
			blocks := make([]string, 0, len(c.Body.Blocks))
			var unknown []string
			for _, block := range c.Body.Blocks {
				blocks = append(blocks, strings.Join(append([]string{block.Type}, block.Labels...), "."))

				for name, attr := range block.Body.Attributes {
					if _, ok := c.String(attr.Expr); !ok && c.Unknown(attr.Expr.Range()) && !strings.Contains(string(c.Src[attr.Expr.Range().Start.Byte:attr.Expr.Range().End.Byte]), `"`) {
						unknown = append(unknown, name)
					}
				}

				if block.Type == "resource" && block.Labels[0] == "azurerm_thing" && c.Func.Name.Name == "basic" {
					pass.Reportf(c.Pos(block.TypeRange.Start.Byte), "block %s", block.Labels[0])
				}
			}

			slices.Sort(unknown)
			pass.Reportf(c.Lit.Pos(), "config in %s: %s includes=%d unknown=%s", c.Func.Name.Name, strings.Join(blocks, ","), len(c.Full())-1, strings.Join(unknown, ","))
		}

		return nil, nil
	},
}

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	analysistest.Run(t, filepath.Join(filepath.Dir(filename), "testdata"), describe, "example")
}
