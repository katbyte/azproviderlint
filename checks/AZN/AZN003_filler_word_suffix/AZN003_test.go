package AZN003

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level words; must finish before parallel tests resume
func TestAZN003(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, "azn003", "azn003/migration")

	t.Cleanup(func() { words = nil })
	for _, word := range []string{"settings", "details, info"} {
		if err := Analyzer.Flags.Set("word", word); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "azn003/custom")
}
