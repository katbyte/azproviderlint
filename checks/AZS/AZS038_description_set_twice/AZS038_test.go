package AZS038

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAZS038(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")
	analysistest.Run(t, testdata, Analyzer, "azs038", "azs038/migration")

	for _, where := range []string{"functions", "lists"} {
		if err := Analyzer.Flags.Set("places", where); err != nil {
			t.Fatal(err)
		}
	}
	analysistest.Run(t, testdata, Analyzer, "azs038places")
	clear(in)

	if err := Analyzer.Flags.Set("places", "everywhere"); err == nil {
		t.Error("a place that is not one should be refused")
	}
}
