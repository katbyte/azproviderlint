package AZS010

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAZS010(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	testdata := filepath.Join(filepath.Dir(filename), "testdata")
	analysistest.Run(t, testdata, Analyzer, "azs010", "azs010/migration", "azs010/migrations")

	// the field is matched whatever its case
	for _, field := range []string{plain, markdown} {
		if err := Analyzer.Flags.Set("use", strings.ToLower(field)); err != nil {
			t.Fatal(err)
		}
		analysistest.RunWithSuggestedFixes(t, testdata, Analyzer, "azs010"+strings.ToLower(field))
	}

	if err := Analyzer.Flags.Set("use", both); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, testdata, Analyzer, "azs010both")

	if err := Analyzer.Flags.Set("use", either); err != nil {
		t.Fatal(err)
	}

	for _, where := range []string{"functions", "lists"} {
		if err := Analyzer.Flags.Set("places", where); err != nil {
			t.Fatal(err)
		}
	}
	analysistest.Run(t, testdata, Analyzer, "azs010places")
	clear(in)

	if err := Analyzer.Flags.Set("use", "sometimes"); err == nil {
		t.Error("a field that is not one should be refused")
	}

	if err := Analyzer.Flags.Set("places", "everywhere"); err == nil {
		t.Error("a place that is not one should be refused")
	}
}
