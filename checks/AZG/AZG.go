// Package AZG collects the general Go style & readability checks.
package AZG

import (
	"golang.org/x/tools/go/analysis"

	AZG001 "github.com/katbyte/azproviderlint/checks/AZG/AZG001_combine_err_assignment_and_check"
	AZG002 "github.com/katbyte/azproviderlint/checks/AZG/AZG002_address_of_single_use_temporary"
	AZG003 "github.com/katbyte/azproviderlint/checks/AZG/AZG003_pointer_to_enum_conversion"
	AZG004 "github.com/katbyte/azproviderlint/checks/AZG/AZG004_zero_value_init_pointer_from"
	AZG005 "github.com/katbyte/azproviderlint/checks/AZG/AZG005_single_use_temporary"
	AZG006 "github.com/katbyte/azproviderlint/checks/AZG/AZG006_single_use_call_argument"
	AZG007 "github.com/katbyte/azproviderlint/checks/AZG/AZG007_redundant_zero_value_field"
	AZG008 "github.com/katbyte/azproviderlint/checks/AZG/AZG008_unchecked_nil_dereference"
	AZG009 "github.com/katbyte/azproviderlint/checks/AZG/AZG009_pointer_from_enum_conversion"
	AZG010 "github.com/katbyte/azproviderlint/checks/AZG/AZG010_unneeded_import_alias"
	AZG014 "github.com/katbyte/azproviderlint/checks/AZG/AZG014_forbidden_package_import"
	AZG015 "github.com/katbyte/azproviderlint/checks/AZG/AZG015_forbidden_type_use"
	AZG016 "github.com/katbyte/azproviderlint/checks/AZG/AZG016_nil_error_printed"
)

// Checks contains all AZG (general Go style & readability) analyzers.
var Checks = []*analysis.Analyzer{
	AZG001.Analyzer,
	AZG002.Analyzer,
	AZG003.Analyzer,
	AZG004.Analyzer,
	AZG005.Analyzer,
	AZG006.Analyzer,
	AZG007.Analyzer,
	AZG008.Analyzer,
	AZG009.Analyzer,
	AZG010.Analyzer,
	AZG014.Analyzer,
	AZG015.Analyzer,
	AZG016.Analyzer,
}
