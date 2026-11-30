package AZS034

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level values; must finish before parallel tests resume
func TestAZS034(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, "azs034")

	t.Cleanup(func() { values = nil })
	for _, value := range []string{"NotSet", "unspecified, Unknown"} {
		if err := Analyzer.Flags.Set("value", value); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "azs034/custom")
}
