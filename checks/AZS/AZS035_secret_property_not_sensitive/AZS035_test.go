package AZS035

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level names; must finish before parallel tests resume
func TestAZS035(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, "azs035", "azs035/migration")

	if err := Analyzer.Flags.Set("name", "("); err == nil {
		t.Error("a name that is not a regular expression was accepted")
	}

	t.Cleanup(func() { names = nil })
	for _, name := range []string{`_key$`, `(^|_)token$`} {
		if err := Analyzer.Flags.Set("name", name); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "azs035/custom")
}
