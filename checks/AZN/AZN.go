// Package AZN collects the naming checks.
package AZN

import (
	"golang.org/x/tools/go/analysis"

	AZN006 "github.com/katbyte/azproviderlint/checks/AZN/AZN006_base64_suffix"
)

// Checks contains all AZN (naming) analyzers.
var Checks = []*analysis.Analyzer{
	AZN006.Analyzer,
}
