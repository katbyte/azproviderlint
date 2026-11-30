package AZN005

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level abbreviations; must finish before parallel tests resume
func TestAZN005(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, "azn005/unset")

	for _, bad := range []string{"rg", "=resource_group", "rg=", "resource_grp=resource_group"} {
		if err := Analyzer.Flags.Set("abbreviation", bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}

	t.Cleanup(func() { clear(abbreviations) })
	for _, pair := range []string{"rg=resource_group", "vm=virtual_machine, vnet=virtual_network"} {
		if err := Analyzer.Flags.Set("abbreviation", pair); err != nil {
			t.Fatal(err)
		}
	}

	analysistest.Run(t, testdata, Analyzer, "azn005", "azn005/migration")
}
