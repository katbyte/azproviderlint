// Package AZM collects the state migration checks.
package AZM

import (
	"golang.org/x/tools/go/analysis"

	AZM002 "github.com/katbyte/azproviderlint/checks/AZM/AZM002_migration_schema_not_written_out"
)

// Checks contains all AZM (state migration) analyzers.
var Checks = []*analysis.Analyzer{
	AZM002.Analyzer,
}
