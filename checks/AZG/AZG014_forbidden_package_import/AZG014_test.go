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

	for _, rule := range []string{`{}`, `{"within": ["a"]}`, `{"package": ["a"]}`, `{"within": ["a/"], "package": ["b"]}`, `{"within": ["a"], "package": ["b"], "test-only": ["c/d"]}`, `{"within": ["a"], "package": ["b"], "other": true}`, `not json`} {
		if err := Analyzer.Flags.Set("rule", rule); err == nil {
			t.Errorf("rule %s should be refused", rule)
		}
	}

	// every rule is in force at once: a provider's own, one with shared test code named, and one that checks tests too
	provider := "github.com/hashicorp/terraform-provider-azurerm/internal/"
	for _, rule := range []string{
		`{"within": ["` + provider + `services", "` + provider + `sdk", "` + provider + `preflight"], "package": ["` + provider + `clients"]}`,
		`{"within": ["example.com/mod/light"], "package": ["example.com/mod/heavy"], "test-only": ["fixtures"]}`,
		`{"within": ["example.com/mod/light/e"], "package": ["example.com/mod/heavy", "example.com/mod/heavier"]}`,
		`{"within": ["example.com/withtests/light"], "package": ["example.com/withtests/heavy"], "test-only": ["testhelpers"], "tests": true}`,
	} {
		if err := Analyzer.Flags.Set("rule", rule); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, provider+"...", "example.com/mod/...", "example.com/withtests/...")
	lines = nil
}
