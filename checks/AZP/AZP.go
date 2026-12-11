// Package AZP collects the provider-wide convention checks.
package AZP

import (
	"golang.org/x/tools/go/analysis"

	AZP001 "github.com/katbyte/azproviderlint/checks/AZP/AZP001_microsoft_docs_url_locale"
	AZP002 "github.com/katbyte/azproviderlint/checks/AZP/AZP002_resource_missing_data_source"
	AZP003 "github.com/katbyte/azproviderlint/checks/AZP/AZP003_data_source_missing_properties"
	AZP004 "github.com/katbyte/azproviderlint/checks/AZP/AZP004_registration_entries_sorted"
	AZP005 "github.com/katbyte/azproviderlint/checks/AZP/AZP005_case_insensitive_segments_feature_flag"
	AZP006 "github.com/katbyte/azproviderlint/checks/AZP/AZP006_helper_package_not_named_helpers"
	AZP007 "github.com/katbyte/azproviderlint/checks/AZP/AZP007_moved_urls"
	AZP008 "github.com/katbyte/azproviderlint/checks/AZP/AZP008_error_message_format"
	AZP009 "github.com/katbyte/azproviderlint/checks/AZP/AZP009_sensitive_value_no_ephemeral_resource"
)

// Checks contains all AZP (provider-wide convention) analyzers.
var Checks = []*analysis.Analyzer{
	AZP001.Analyzer,
	AZP002.Analyzer,
	AZP003.Analyzer,
	AZP004.Analyzer,
	AZP005.Analyzer,
	AZP006.Analyzer,
	AZP007.Analyzer,
	AZP008.Analyzer,
	AZP009.Analyzer,
}
