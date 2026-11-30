// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN005 "github.com/katbyte/azproviderlint/checks/AZN/AZN005_abbreviated_property_name"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN005.Analyzer,
}
