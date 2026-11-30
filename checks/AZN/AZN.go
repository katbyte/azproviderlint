// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN004 "github.com/katbyte/azproviderlint/checks/AZN/AZN004_separate_sku_properties"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN004.Analyzer,
}
