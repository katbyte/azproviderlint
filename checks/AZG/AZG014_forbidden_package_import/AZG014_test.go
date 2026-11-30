package AZG014

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level rules; must finish before parallel tests resume
func TestAZG014(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	// with no rule set nothing is checked, and nothing is passed on
	analysistest.Run(t, testdata, Analyzer, "example.com/unset/...")

	for _, rule := range []string{`{}`, `{"within": ["a"]}`, `{"within": ["a/"], "package": ["b"]}`, `{"within": ["a"], "package": ["b"], "allow": [""]}`, `{"within": ["a"], "package": ["b"], "other": true}`, `not json`} {
		if err := Analyzer.Flags.Set("rule", rule); err == nil {
			t.Errorf("rule %s should be refused", rule)
		}
	}

	// every rule is in force at once: one for a few folders, one that allows a package of shared test code, one that checks tests as a rule does unless told not to, and one
	// that takes in a whole tree and allows the few packages named
	provider := "github.com/hashicorp/terraform-provider-azurerm/internal/"
	for _, rule := range []string{
		`{"within": ["` + provider + `services/...", "` + provider + `sdk/...", "` + provider + `preflight/..."], "package": ["` + provider + `clients"], "tests": false}`,
		`{"within": ["example.com/mod/light/..."], "package": ["example.com/mod/heavy"], "allow": ["example.com/mod/light/fixtures"], "tests": false}`,
		`{"within": ["example.com/mod/light/e"], "package": ["example.com/mod/heavy", "example.com/mod/heavier"]}`,
		`{"within": ["example.com/withtests/light/..."], "package": ["example.com/withtests/heavy"], "allow": ["example.com/withtests/light/testhelpers"]}`,
		`{"within": ["example.com/allow/..."], "package": ["example.com/allow/heavy"], "allow": ["example.com/allow", "example.com/allow/glue", "example.com/allow/cmd/..."]}`,
	} {
		if err := Analyzer.Flags.Set("rule", rule); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, provider+"...", "example.com/mod/...", "example.com/withtests/...", "example.com/allow/...")
	lines = nil

	// with nothing said about where, the module being checked is held to it, and a way there through another module is reported where it starts
	if err := Analyzer.Flags.Set("rule", `{"package": ["example.com/heavy"], "allow": ["example.com/own/glue"]}`); err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, filepath.Join(testdata, "module"), Analyzer, "./...")
	lines = nil

	// With tags the imports are read as the code would be built with them: a file the tags leave out does not count, and one they bring in
	// does. The same rule without them reports the framework's every user, which is the case the tags are for.
	if err := Analyzer.Flags.Set("rule", `{"within": ["example.com/tagged/services/...", "example.com/tagged/only/services/..."], "package": ["example.com/tagged/heavy"], "allow": ["example.com/tagged/services/helpers"], "tags": ["slim"]}`); err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, testdata, Analyzer, "example.com/tagged/services/...", "example.com/tagged/framework", "example.com/tagged/chain", "example.com/tagged/onlyslim")

	// a report in a file only built with the tags lands in that file
	var said []string
	analysistest.Run(collect(func(message string) { said = append(said, message) }), testdata, Analyzer, "example.com/tagged/only/...")
	if len(said) != 1 || !strings.Contains(said[0], "external.go:5:8: unexpected diagnostic: this package must not import example.com/tagged/heavy when built with -tags=slim") {
		t.Errorf("want one report in external.go, got %q", said)
	}

	for _, rule := range []string{`{"package": ["a"], "tags": [""]}`, `{"package": ["a"], "tags": ["!slim"]}`, `{"package": ["a"], "tags": ["a,b"]}`} {
		if err := Analyzer.Flags.Set("rule", rule); err == nil {
			t.Errorf("rule %s should be refused", rule)
		}
	}

	lines, tagged.ways = nil, nil
}

// collect takes what a run finds wrong, in place of failing the test with it.
type collect func(message string)

func (c collect) Errorf(format string, args ...any) { c(fmt.Sprintf(format, args...)) }
