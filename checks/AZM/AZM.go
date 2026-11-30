// Package AZM collects the state migration checks.
package AZM

import (
	"golang.org/x/tools/go/analysis"

	AZM003 "github.com/katbyte/azproviderlint/checks/AZM/AZM003_schema_version_not_after_last_migration"
)

// Checks contains all AZM (state migration) analyzers.
var Checks = []*analysis.Analyzer{
	AZM003.Analyzer,
}
