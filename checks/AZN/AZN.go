// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN007 "github.com/katbyte/azproviderlint/checks/AZN/AZN007_resource_id_suffix"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN007.Analyzer,
}
