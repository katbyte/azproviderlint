package AZG014

import (
	"path/filepath"
	"runtime"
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
}
