// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN003 "github.com/katbyte/azproviderlint/checks/AZN/AZN003_filler_word_suffix"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN003.Analyzer,
}
