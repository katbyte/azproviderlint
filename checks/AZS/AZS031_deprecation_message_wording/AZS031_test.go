package AZS031

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level patterns; must finish before parallel tests resume
func TestAZS031(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, "azs031")

	if err := Analyzer.Flags.Set("pattern", "("); err == nil {
		t.Error("a pattern that is not a regular expression was accepted")
	}

	t.Cleanup(func() { patterns = nil })
	for _, pattern := range []string{"^Deprecated: use `[a-z_]+`\\.$", "^Removed in the next major version\\.$"} {
		if err := Analyzer.Flags.Set("pattern", pattern); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "azs031/custom")
}
