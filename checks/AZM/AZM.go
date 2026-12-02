// Package AZM collects the state migration checks.
package AZM

import (
	"golang.org/x/tools/go/analysis"

	AZM001 "github.com/katbyte/azproviderlint/checks/AZM/AZM001_migration_schema_extra_fields"
	AZM002 "github.com/katbyte/azproviderlint/checks/AZM/AZM002_migration_schema_not_written_out"
	AZM003 "github.com/katbyte/azproviderlint/checks/AZM/AZM003_schema_version_not_after_last_migration"
	AZM004 "github.com/katbyte/azproviderlint/checks/AZM/AZM004_migration_file_name"
)

// Checks contains all AZM (state migration) analyzers.
var Checks = []*analysis.Analyzer{
	AZM001.Analyzer,
	AZM002.Analyzer,
	AZM003.Analyzer,
	AZM004.Analyzer,
}
