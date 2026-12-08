// Package AZT collects the acceptance testing checks.
package AZT

import (
	"golang.org/x/tools/go/analysis"

	AZT001 "github.com/katbyte/azproviderlint/checks/AZT/AZT001_acceptance_test_external_package"
	AZT002 "github.com/katbyte/azproviderlint/checks/AZT/AZT002_credentials_from_environment"
	AZT003 "github.com/katbyte/azproviderlint/checks/AZT/AZT003_misnamed_acceptance_test"
	AZT004 "github.com/katbyte/azproviderlint/checks/AZT/AZT004_acceptance_test_not_named_test_acc"
	AZT006 "github.com/katbyte/azproviderlint/checks/AZT/AZT006_update_test_single_config"
	AZT007 "github.com/katbyte/azproviderlint/checks/AZT/AZT007_stray_acc_in_test_name"
	AZT008 "github.com/katbyte/azproviderlint/checks/AZT/AZT008_test_file_not_named_after_resource"
	AZT009 "github.com/katbyte/azproviderlint/checks/AZT/AZT009_testdata_file_missing"
	AZT010 "github.com/katbyte/azproviderlint/checks/AZT/AZT010_testdata_file_unused"
	AZT011 "github.com/katbyte/azproviderlint/checks/AZT/AZT011_test_callback_poll_without_deadline"
	AZT012 "github.com/katbyte/azproviderlint/checks/AZT/AZT012_test_step_missing_exists_or_import"
	AZT013 "github.com/katbyte/azproviderlint/checks/AZT/AZT013_test_resource_struct_name"
	AZT015 "github.com/katbyte/azproviderlint/checks/AZT/AZT015_resource_group_not_named_acctest"
	AZT016 "github.com/katbyte/azproviderlint/checks/AZT/AZT016_test_location_written_out"
	AZT017 "github.com/katbyte/azproviderlint/checks/AZT/AZT017_test_config_interpolation_only"
	AZT018 "github.com/katbyte/azproviderlint/checks/AZT/AZT018_test_config_legacy_index"
	AZT019 "github.com/katbyte/azproviderlint/checks/AZT/AZT019_test_config_slash_comment"
	AZT020 "github.com/katbyte/azproviderlint/checks/AZT/AZT020_test_config_name_not_snake_case"
	AZT021 "github.com/katbyte/azproviderlint/checks/AZT/AZT021_test_config_quoted_reference"
	AZT022 "github.com/katbyte/azproviderlint/checks/AZT/AZT022_test_harness_called_directly"
	AZT023 "github.com/katbyte/azproviderlint/checks/AZT/AZT023_resource_group_name_not_random"
	AZT024 "github.com/katbyte/azproviderlint/checks/AZT/AZT024_test_expiry_date_written_out"
	AZT025 "github.com/katbyte/azproviderlint/checks/AZT/AZT025_test_email_domain"
	AZT026 "github.com/katbyte/azproviderlint/checks/AZT/AZT026_test_config_mixed_placeholders"
	AZT027 "github.com/katbyte/azproviderlint/checks/AZT/AZT027_test_name_repeated"
	AZT028 "github.com/katbyte/azproviderlint/checks/AZT/AZT028_test_workaround_no_comment"
	AZT029 "github.com/katbyte/azproviderlint/checks/AZT/AZT029_test_id_written_out"
	AZT030 "github.com/katbyte/azproviderlint/checks/AZT/AZT030_test_config_call_loop"
	AZT031 "github.com/katbyte/azproviderlint/checks/AZT/AZT031_purge_protection_long_retention"
	AZT032 "github.com/katbyte/azproviderlint/checks/AZT/AZT032_test_depends_on_redundant"
	AZT033 "github.com/katbyte/azproviderlint/checks/AZT/AZT033_import_config_written_out"
)

// Checks contains all AZT (acceptance testing) analyzers.
var Checks = []*analysis.Analyzer{
	AZT001.Analyzer,
	AZT002.Analyzer,
	AZT003.Analyzer,
	AZT004.Analyzer,
	AZT006.Analyzer,
	AZT007.Analyzer,
	AZT008.Analyzer,
	AZT009.Analyzer,
	AZT010.Analyzer,
	AZT011.Analyzer,
	AZT012.Analyzer,
	AZT013.Analyzer,
	AZT015.Analyzer,
	AZT016.Analyzer,
	AZT017.Analyzer,
	AZT018.Analyzer,
	AZT019.Analyzer,
	AZT020.Analyzer,
	AZT021.Analyzer,
	AZT022.Analyzer,
	AZT023.Analyzer,
	AZT024.Analyzer,
	AZT025.Analyzer,
	AZT026.Analyzer,
	AZT027.Analyzer,
	AZT028.Analyzer,
	AZT029.Analyzer,
	AZT030.Analyzer,
	AZT031.Analyzer,
	AZT032.Analyzer,
	AZT033.Analyzer,
}
