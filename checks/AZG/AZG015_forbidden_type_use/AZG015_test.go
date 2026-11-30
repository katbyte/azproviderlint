package AZG015

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level rules; must finish before parallel tests resume
func TestAZG015(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	// with no rule set nothing is checked
	analysistest.Run(t, testdata, Analyzer, "example.com/unset")

	for _, rule := range []string{`{}`, `{"allow": ["a"]}`, `{"type": ["a/b"]}`, `{"type": ["a.b/c"]}`, `{"type": ["a/b."]}`, `{"type": ["a/b.C"], "allow": ["a/"]}`, `{"type": ["a/b.C"], "other": true}`, `not json`} {
		if err := Analyzer.Flags.Set("rule", rule); err == nil {
			t.Errorf("rule %s should be refused", rule)
		}
	}

	for _, rule := range []string{
		`{"type": ["example.com/app/clients.Client"], "allow": ["example.com/app/clients/...", "example.com/app/testclient"], "instead": "use the lookups", "tests": false}`,
		`{"type": ["example.com/app/legacy.Thing"]}`,
	} {
		if err := Analyzer.Flags.Set("rule", rule); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "example.com/app/...")
	bans = nil
}
