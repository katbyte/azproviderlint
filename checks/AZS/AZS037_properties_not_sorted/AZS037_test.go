package AZS037

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAZS037(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	analysistest.Run(t, filepath.Join(filepath.Dir(filename), "testdata"), Analyzer, "azs037")
}

//nolint:paralleltest // changes the package-level names; must finish before parallel tests resume
func TestAZS037First(t *testing.T) {
	if err := Analyzer.Flags.Set("first", "virtual_network_id"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { first = map[string]bool{} })

	_, filename, _, _ := runtime.Caller(0)
	analysistest.Run(t, filepath.Join(filepath.Dir(filename), "testdata"), Analyzer, "azs037/first")
}
