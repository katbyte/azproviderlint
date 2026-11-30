// Package AZM collects the state migration checks.
package AZM

import (
	"golang.org/x/tools/go/analysis"

	AZM004 "github.com/katbyte/azproviderlint/checks/AZM/AZM004_migration_file_name"
)

// Checks contains all AZM (state migration) analyzers.
var Checks = []*analysis.Analyzer{
	AZM004.Analyzer,
}
