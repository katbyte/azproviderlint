// Package AZM collects the state migration checks.
package AZM

import (
	"golang.org/x/tools/go/analysis"

	AZM005 "github.com/katbyte/azproviderlint/checks/AZM/AZM005_migration_missing_test"
)

// Checks contains all AZM (state migration) analyzers.
var Checks = []*analysis.Analyzer{
	AZM005.Analyzer,
}
