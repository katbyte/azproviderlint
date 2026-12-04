package AZM004

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAZM004(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	analysistest.Run(t, filepath.Join(filepath.Dir(filename), "testdata"), Analyzer, "azm004", "azm004/migration")

	// a name in front of the versions can be asked for
	if err := Analyzer.Flags.Set("resource-prefix", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, filepath.Join(filepath.Dir(filename), "testdata"), Analyzer, "azm004prefix", "azm004prefix/migration")

	if err := Analyzer.Flags.Set("resource-prefix", "false"); err != nil {
		t.Fatal(err)
	}
}
