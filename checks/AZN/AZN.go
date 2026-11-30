// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN002 "github.com/katbyte/azproviderlint/checks/AZN/AZN002_percentage_suffix"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN002.Analyzer,
}
