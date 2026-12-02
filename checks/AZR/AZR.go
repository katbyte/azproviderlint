// Package AZR collects the resource implementation checks.
package AZR

import (
	"golang.org/x/tools/go/analysis"

	AZR001 "github.com/katbyte/azproviderlint/checks/AZR/AZR001_set_id_dereferenced_pointer"
	AZR002 "github.com/katbyte/azproviderlint/checks/AZR/AZR002_combined_create_update_method"
	AZR003 "github.com/katbyte/azproviderlint/checks/AZR/AZR003_resource_data_get_in_delete"
	AZR004 "github.com/katbyte/azproviderlint/checks/AZR/AZR004_resource_id_equality_comparison"
	AZR006 "github.com/katbyte/azproviderlint/checks/AZR/AZR006_stop_context_without_timeouts"
	AZR007 "github.com/katbyte/azproviderlint/checks/AZR/AZR007_state_change_conf_custom_poller"
	AZR008 "github.com/katbyte/azproviderlint/checks/AZR/AZR008_flatten_returns_nil_slice"
	AZR009 "github.com/katbyte/azproviderlint/checks/AZR/AZR009_lifecycle_logging"
	AZR010 "github.com/katbyte/azproviderlint/checks/AZR/AZR010_flatten_handles_nil_input"
	AZR011 "github.com/katbyte/azproviderlint/checks/AZR/AZR011_typed_type_missing_sdk_assertion"
	AZR012 "github.com/katbyte/azproviderlint/checks/AZR/AZR012_import_check_ignores_overwrite_flag"
	AZR013 "github.com/katbyte/azproviderlint/checks/AZR/AZR013_raw_config_unknown_value"
	AZR014 "github.com/katbyte/azproviderlint/checks/AZR/AZR014_id_parser_error_wrapped"
	AZR015 "github.com/katbyte/azproviderlint/checks/AZR/AZR015_create_callback_missing_identity"
	AZR016 "github.com/katbyte/azproviderlint/checks/AZR/AZR016_update_returns_after_one_change"
	AZR017 "github.com/katbyte/azproviderlint/checks/AZR/AZR017_long_running_call_not_polled"
	AZR022 "github.com/katbyte/azproviderlint/checks/AZR/AZR022_read_location_not_normalised"
	AZR024 "github.com/katbyte/azproviderlint/checks/AZR/AZR024_create_missing_existing_check"
	AZR025 "github.com/katbyte/azproviderlint/checks/AZR/AZR025_read_identity_not_set"
	AZR027 "github.com/katbyte/azproviderlint/checks/AZR/AZR027_write_only_value_not_read_with_helper"
)

// Checks contains all AZR (resource implementation) analyzers.
var Checks = []*analysis.Analyzer{
	AZR001.Analyzer,
	AZR002.Analyzer,
	AZR003.Analyzer,
	AZR004.Analyzer,
	AZR006.Analyzer,
	AZR007.Analyzer,
	AZR008.Analyzer,
	AZR009.Analyzer,
	AZR010.Analyzer,
	AZR011.Analyzer,
	AZR012.Analyzer,
	AZR013.Analyzer,
	AZR014.Analyzer,
	AZR015.Analyzer,
	AZR016.Analyzer,
	AZR017.Analyzer,
	AZR022.Analyzer,
	AZR024.Analyzer,
	AZR025.Analyzer,
	AZR027.Analyzer,
}
