package AZP009

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

//nolint:paralleltest // changes the package-level package and within lists; must finish before parallel tests resume
func TestAZP009(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")

	analysistest.Run(t, testdata, Analyzer, provider+"...")

	// a list given in the settings replaces the default; both are package state, so this cannot run beside anything else
	was, wasWithin := banned, within
	for name, path := range map[string]string{"package": "example.com/mod/heavy", "within": "example.com/mod/light"} {
		if err := Analyzer.Flags.Set(name, path); err != nil {
			t.Fatal(err)
		}

		if err := Analyzer.Flags.Set(name, path+"/"); err == nil {
			t.Errorf("%s %q should be refused", name, path+"/")
		}
	}

	if !slices.Equal(banned, []string{"example.com/mod/heavy"}) || !slices.Equal(within, []string{"example.com/mod/light"}) {
		t.Errorf("lists given in the settings: got %q and %q", banned, within)
	}

	analysistest.Run(t, testdata, Analyzer, "example.com/mod/...")
	banned, within = was, wasWithin
}
