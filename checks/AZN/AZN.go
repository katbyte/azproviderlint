// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN001 "github.com/katbyte/azproviderlint/checks/AZN/AZN001_unit_without_in"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN001.Analyzer,
}
