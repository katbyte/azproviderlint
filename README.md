# azproviderlint

[![GitHub release](https://img.shields.io/github/v/release/katbyte/azproviderlint?color=blueviolet)](https://github.com/katbyte/azproviderlint/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/katbyte/azproviderlint?label=go&color=00ADD8)](https://github.com/katbyte/azproviderlint/blob/main/go.mod)
[![License](https://img.shields.io/github/license/katbyte/azproviderlint?color=blue)](https://github.com/katbyte/azproviderlint/blob/main/LICENSE)
![build](https://github.com/katbyte/azproviderlint/actions/workflows/build.yaml/badge.svg)
![lint](https://github.com/katbyte/azproviderlint/actions/workflows/pr-golangci-lint.yaml/badge.svg)
![CodeQL](https://github.com/katbyte/azproviderlint/actions/workflows/codeql-analysis.yml/badge.svg)
[![coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/katbyte/azproviderlint/badges/coverage.json)](https://github.com/katbyte/azproviderlint/actions/workflows/coverage.yaml)

Lint rules for the [Terraform AzureRM provider](https://github.com/hashicorp/terraform-provider-azurerm). Each rule catches one mistake that comes up in provider code, from schema fields that break at plan time to pointer dereferences that panic when Azure leaves a field out. Most rules can fix what they find.

It runs on its own or as a [golangci-lint](https://golangci-lint.run/) plugin. The rules are ordinary Go `analysis` passes.

## Quick start

```bash
go install github.com/katbyte/azproviderlint@latest
azproviderlint ./...
```

That runs every rule. To run some of them, name them. A category on its own (`-AZG`) means every rule in it.

```bash
azproviderlint -AZG001 ./...
azproviderlint -AZR001 -AZR003 ./...
azproviderlint -AZG ./...
azproviderlint -AZG -AZR001 ./...
```

Add `-fix` to apply the suggested fixes. Read the diff afterwards. Each rule's README says what its fix does and when to be careful.

## Rules

Rules are named `AZ`, a category letter, and a number. The letters follow [tfproviderlint](https://github.com/bflad/tfproviderlint) where the categories overlap.

### AZG - General Go Style / Readability

| Rule | Description |
|------|-------------|
| [AZG000](checks/AZG/AZG000_azignore_missing_reason) | azignore directives must give a reason |
| [AZG001](checks/AZG/AZG001_combine_err_assignment_and_check) | combine err assignment and check into one if |
| [AZG002](checks/AZG/AZG002_address_of_single_use_temporary) | use new() instead of a single-use temporary's address |
| [AZG003](checks/AZG/AZG003_pointer_to_enum_conversion) | use pointer.ToEnum for enum conversions |
| [AZG004](checks/AZG/AZG004_zero_value_init_pointer_from) | use pointer.From instead of nil-check dereference |
| [AZG005](checks/AZG/AZG005_single_use_temporary) | inline single-use variable only used in a later assignment or return |
| [AZG006](checks/AZG/AZG006_single_use_call_argument) | inline single-use variable only used in a later function call |
| [AZG007](checks/AZG/AZG007_redundant_zero_value_field) | omit struct literal fields explicitly set to their zero value |
| [AZG008](checks/AZG/AZG008_unchecked_nil_dereference) | pointer dereferences must have a nil guard or use pointer.From |
| [AZG009](checks/AZG/AZG009_pointer_from_enum_conversion) | use pointer.FromEnum for enum conversions |
| [AZG010](checks/AZG/AZG010_unneeded_import_alias) | drop import aliases that are not needed |
| [AZG014](checks/AZG/AZG014_forbidden_package_import) | a package may only be imported by the packages allowed to, directly or through another package |
| [AZG015](checks/AZG/AZG015_forbidden_type_use) | a type may only be used by the packages allowed to |
| [AZG016](checks/AZG/AZG016_nil_error_printed) | an error must not be printed when it is nil |

### AZP - Provider-Wide Conventions

| Rule | Description |
|------|-------------|
| [AZP001](checks/AZP/AZP001_microsoft_docs_url_locale) | Microsoft docs URLs must not carry a locale segment like /en-us/ |
| [AZP002](checks/AZP/AZP002_resource_missing_data_source) | registered resources must have a same-named data source |
| [AZP003](checks/AZP/AZP003_data_source_missing_properties) | data sources must expose their same-named resource's properties |
| [AZP004](checks/AZP/AZP004_registration_entries_sorted) | registration entries must be sorted alphabetically |
| [AZP005](checks/AZP/AZP005_case_insensitive_segments_feature_flag) | do not set the case-insensitive segments feature flag |
| [AZP006](checks/AZP/AZP006_helper_package_not_named_helpers) | a service's shared code belongs in helpers, not helper |
| [AZP007](checks/AZP/AZP007_moved_urls) | URLs must use the address the page has moved to |
| [AZP008](checks/AZP/AZP008_error_message_format) | error messages must be formatted correctly |

### AZR - Resource Implementation

| Rule | Description |
|------|-------------|
| [AZR001](checks/AZR/AZR001_set_id_dereferenced_pointer) | SetId must use a resource id formatter/parser |
| [AZR002](checks/AZR/AZR002_combined_create_update_method) | separate Create and Update methods |
| [AZR003](checks/AZR/AZR003_resource_data_get_in_delete) | no d.Get in Delete functions |
| [AZR004](checks/AZR/AZR004_resource_id_equality_comparison) | compare resource id types with resourceids.Match |
| [AZR006](checks/AZR/AZR006_stop_context_without_timeouts) | use timeouts wrappers, not StopContext |
| [AZR007](checks/AZR/AZR007_state_change_conf_custom_poller) | use custom pollers instead of StateChangeConf and Retry |
| [AZR008](checks/AZR/AZR008_flatten_returns_nil_slice) | flatten functions must return empty slices/maps, not nil |
| [AZR009](checks/AZR/AZR009_lifecycle_logging) | no lifecycle narration logging in Create/Read/Update/Delete |
| [AZR010](checks/AZR/AZR010_flatten_handles_nil_input) | flatten functions handle nil input themselves, not their callers |
| [AZR011](checks/AZR/AZR011_typed_type_missing_sdk_assertion) | typed resources must assert the sdk interface they implement |
| [AZR012](checks/AZR/AZR012_import_check_ignores_overwrite_flag) | the already-exists check on create must sit inside the overwrite feature flag check |
| [AZR013](checks/AZR/AZR013_raw_config_unknown_value) | raw config read while planning must be checked with IsKnown first |
| [AZR014](checks/AZR/AZR014_id_parser_error_wrapped) | an ID parser's error must be returned as it is |
| [AZR015](checks/AZR/AZR015_create_callback_missing_identity) | the create callback of a resource with an identity must set the identity too |
| [AZR016](checks/AZR/AZR016_update_returns_after_one_change) | an update must not return after handling one changed property while others are still to be looked at |
| [AZR017](checks/AZR/AZR017_long_running_call_not_polled) | a long-running SDK call must use its ThenPoll form when it has one |
| [AZR022](checks/AZR/AZR022_read_location_not_normalised) | a read must normalise the location it saves |
| [AZR024](checks/AZR/AZR024_create_missing_existing_check) | a resource's create must check for an existing resource |
| [AZR025](checks/AZR/AZR025_read_identity_not_set) | the read of a resource with an identity must set the identity |
| [AZR027](checks/AZR/AZR027_write_only_value_not_read_with_helper) | a write-only value must be read with GetWriteOnly |

### AZD - Data Sources

| Rule | Description |
|------|-------------|
| [AZD001](checks/AZD/AZD001_data_source_empty_set_id) | data sources must error when not found, not SetId("") |
| [AZD002](checks/AZD/AZD002_data_source_mark_as_gone) | data sources must error when not found, not MarkAsGone |

### AZS - Schema & Typed SDK Models

| Rule | Description |
|------|-------------|
| [AZS001](checks/AZS/AZS001_typed_sdk_model_64bit_types) | typed SDK model numeric fields must be 64-bit (int64/float64) |
| [AZS002](checks/AZS/AZS002_schema_default_type_mismatch) | schema Default values must match the declared Type |
| [AZS003](checks/AZS/AZS003_schema_allows_empty_block) | TypeList blocks must not allow empty blocks |
| [AZS004](checks/AZS/AZS004_enum_validation_possible_values) | enum validation must use the SDK's possible-values helper |
| [AZS005](checks/AZS/AZS005_schema_field_order) | the fields of a schema property must be written in the agreed order |
| [AZS007](checks/AZS/AZS007_optional_computed_missing_comment) | optional+computed fields must have a Note: O+C comment |
| [AZS009](checks/AZS/AZS009_computed_only_field_input_attributes) | computed-only fields must not set input-only schema attributes |
| [AZS010](checks/AZS/AZS010_description_missing) | resources, properties and blocks must have a **description** |
| [AZS011](checks/AZS/AZS011_description_blank) | resource and property **descriptions** must not be blank |
| [AZS012](checks/AZS/AZS012_description_indefinite_article) | resource and property **descriptions** must use the right one of "a" and "an" |
| [AZS013](checks/AZS/AZS013_description_acronym_case) | resource and property **descriptions** must write acronyms in their usual case |
| [AZS014](checks/AZS/AZS014_description_repeats_schema) | resource and property **descriptions** must not repeat what the schema says |
| [AZS015](checks/AZS/AZS015_description_punctuation) | resource and property **descriptions** must be punctuated properly |
| [AZS016](checks/AZS/AZS016_description_product_name_case) | resource and property **descriptions** must capitalise Azure product names |
| [AZS017](checks/AZS/AZS017_description_extra_words) | resource and property **descriptions** must not have extra words |
| [AZS018](checks/AZS/AZS018_description_note) | resource and property **descriptions** must not have a note in them |
| [AZS019](checks/AZS/AZS019_description_question) | resource and property **descriptions** must not be a question |
| [AZS020](checks/AZS/AZS020_description_unknown_name) | resource and property **descriptions** must not name a resource or property that does not exist |
| [AZS022](checks/AZS/AZS022_string_on_off_values) | a string that only takes Enabled or Disabled must be a bool |
| [AZS023](checks/AZS/AZS023_property_is_prefix) | property names must not start with is_ |
| [AZS024](checks/AZS/AZS024_string_missing_validation) | string properties must be validated |
| [AZS025](checks/AZS/AZS025_number_missing_validation) | number properties must be validated |
| [AZS029](checks/AZS/AZS029_write_only_property_wiring) | a write-only property must be tied to its version and to the property it stands in for |
| [AZS030](checks/AZS/AZS030_feature_flag_in_schema) | a feature flag must not be used inside a schema |
| [AZS035](checks/AZS/AZS035_secret_property_not_sensitive) | a property named for a secret must be sensitive |
| [AZS036](checks/AZS/AZS036_removed_property_field_not_tagged) | a deprecated property's model field must be tagged `removedInNextMajorVersion` |

### AZC - Clients & SDK Usage

| Rule | Description |
|------|-------------|
| [AZC001](checks/AZC/AZC001_client_missing_resource_manager_endpoint) | clients must set an explicit resource manager endpoint |

### AZT - Acceptance Testing

| Rule | Description |
|------|-------------|
| [AZT001](checks/AZT/AZT001_acceptance_test_external_package) | acceptance tests must use a _test package |
| [AZT002](checks/AZT/AZT002_credentials_from_environment) | acceptance tests must not read credentials from the environment |
| [AZT003](checks/AZT/AZT003_misnamed_acceptance_test) | TestAcc functions must run an acceptance test |
| [AZT004](checks/AZT/AZT004_acceptance_test_not_named_test_acc) | acceptance tests must be named TestAcc |
| [AZT006](checks/AZT/AZT006_update_test_single_config) | update tests must apply two different configs |
| [AZT007](checks/AZT/AZT007_stray_acc_in_test_name) | acceptance test names must not carry a second Acc |
| [AZT008](checks/AZT/AZT008_test_file_not_named_after_resource) | acceptance tests must be in a file named after the resource's file |
| [AZT009](checks/AZT/AZT009_testdata_file_missing) | files a test names must exist |
| [AZT010](checks/AZT/AZT010_testdata_file_unused) | testdata files must be named by a test |
| [AZT011](checks/AZT/AZT011_test_callback_poll_without_deadline) | a test callback must give its context a deadline before polling with it |
| [AZT012](checks/AZT/AZT012_test_step_missing_exists_or_import) | each step of a resource's test must check the resource exists and be followed by an import step, and each step of a data source's must check a value and not be |
| [AZT013](checks/AZT/AZT013_test_resource_struct_name) | an acceptance test's resource struct must be named after the resource |
| [AZT015](checks/AZT/AZT015_resource_group_not_named_acctest) | resource groups in a test must be named acctest |
| [AZT016](checks/AZT/AZT016_test_location_written_out) | a test must not write out a region |
| [AZT017](checks/AZT/AZT017_test_config_interpolation_only) | a test's Terraform must not wrap a lone expression in quotes |
| [AZT018](checks/AZT/AZT018_test_config_legacy_index) | a test's Terraform must write an index in brackets |
| [AZT019](checks/AZT/AZT019_test_config_slash_comment) | comments in a test's Terraform must start with # |
| [AZT020](checks/AZT/AZT020_test_config_name_not_snake_case) | names in a test's Terraform must be snake_case |
| [AZT021](checks/AZT/AZT021_test_config_quoted_reference) | a test's Terraform must not write a reference in quotes |
| [AZT022](checks/AZT/AZT022_test_harness_called_directly) | tests must run through internal/acceptance |
| [AZT023](checks/AZT/AZT023_resource_group_name_not_random) | resource groups in a test must have a random part in their name |
| [AZT024](checks/AZT/AZT024_test_expiry_date_written_out) | a test must not write out an expiry date |
| [AZT025](checks/AZT/AZT025_test_email_domain) | email addresses in a test must be at example.com |
| [AZT026](checks/AZT/AZT026_test_config_mixed_placeholders) | a test's Terraform must not use a plain placeholder after a numbered one |
| [AZT027](checks/AZT/AZT027_test_name_repeated) | a test's Terraform must refer to a resource, not repeat its name |
| [AZT028](checks/AZT/AZT028_test_workaround_no_comment) | a workaround in a test's Terraform must have a comment saying why |
| [AZT029](checks/AZT/AZT029_test_id_written_out) | a test must not write out a tenant or subscription ID |
| [AZT030](checks/AZT/AZT030_test_config_call_loop) | test config functions must not call each other for ever |
| [AZT031](checks/AZT/AZT031_purge_protection_long_retention) | a key vault in a test with purge protection on must have the shortest retention |
| [AZT032](checks/AZT/AZT032_test_depends_on_redundant) | depends_on in a test must not name something the resource already refers to |
| [AZT033](checks/AZT/AZT033_import_config_written_out) | an import config must take its values from the first resource |

### AZM - State Migrations

| Rule | Description |
|------|-------------|
| [AZM001](checks/AZM/AZM001_migration_schema_extra_fields) | a state migration's schema must keep only what shape old state was |
| [AZM002](checks/AZM/AZM002_migration_schema_not_written_out) | a state migration's schema must be written out, not built from a function or a feature flag |
| [AZM003](checks/AZM/AZM003_schema_version_not_after_last_migration) | a resource's schema version must be one more than its last state migration |
| [AZM004](checks/AZM/AZM004_migration_file_name) | a state migration's file must be named for the versions it goes between |

### AZN - Naming Conventions

No rules yet. Reserved for property naming rules, such as percentages using a `_percentage` suffix rather than `_in_percent`.

### AZV - Validation

| Rule | Description |
|------|-------------|
| [AZV001](checks/AZV/AZV001_error_should_describe_expected_format) | 'invalid format' error messages must describe the expected format |

## Glossary

If you are new to the provider, these come up a lot:

- **Untyped resource**: the original plugin SDK style. A `map[string]*pluginsdk.Schema`, and `d.Get` / `d.Set` to move values in and out of state.
- **Typed resource**: the newer `internal/sdk` style. A Go struct with `tfschema` tags, `Arguments()` / `Attributes()` for the schema, and `metadata.Decode` / `metadata.Encode` instead of `Get` / `Set`.
- **Framework resource**: the Terraform Plugin Framework style, registered through `FrameworkResources()`.
- **Expand / flatten**: `expandFoo` turns config into an SDK request. `flattenFoo` turns an SDK response into what goes in state.
- **Resource ID**: the provider's own parsed form of an Azure resource ID, with a generated formatter and parser per type. See [AZR001](checks/AZR/AZR001_set_id_dereferenced_pointer).
- **go-azure-sdk / go-azure-helpers**: the SDK the provider calls Azure with, and the helper library that provides `pointer.To`, `pointer.From`, and friends.

## Ignoring reports

To skip one rule on one line, add a comment at the end of the line or on the line above it. Say why. A directive without a reason is reported by [AZG000](checks/AZG/AZG000_azignore_missing_reason).

```go
d.SetId(*read.ID) //azignore:AZR001 - legacy resource, ID formatter tracked in #1234

//azignore:AZG001,AZR003 combined form obscures the retry loop here
err := client.Delete(ctx, id)
```

Several rules can be listed with commas. The `-` before the reason is optional. This works under every driver, standalone or golangci-lint.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint rule on that line, so prefer `//azignore` when you can.

## Using it with golangci-lint

The plugin has to be compiled into a custom golangci-lint binary. Add it to `.custom-gcl.yml`:

```yaml
version: v2.12.2
plugins:
  - module: "github.com/katbyte/azproviderlint"
    import: "github.com/katbyte/azproviderlint/plugin"
    version: v0.1.0
```

Build the binary and enable the linter:

```bash
golangci-lint custom
```

```yaml
linters:
  enable:
    - azproviderlint
  settings:
    custom:
      azproviderlint:
        type: module
```

To run only azproviderlint through the custom binary:

```bash
custom-gcl run --enable-only azproviderlint ./...
```

golangci-lint shows one report per line for each linter, and every rule here is the same linter. A line two rules report shows only one of them unless that is switched off:

```yaml
issues:
  uniq-by-line: false
```

golangci-lint keeps the results of earlier runs, and does not notice that a rebuilt binary holds a newer azproviderlint. After changing the version in `.custom-gcl.yml`, clear them:

```bash
custom-gcl cache clean
```

### Choosing rules

Every rule runs by default. Under `settings`, `enable` narrows that to a list and `disable` removes from whatever is enabled. Both accept rule names or whole categories.

```yaml
linters:
  settings:
    custom:
      azproviderlint:
        type: module
        settings:
          enable: [AZG]         # only the AZG rules...
          disable: [AZG005]     # ...except AZG005
```

There is no per-rule flag on the golangci-lint command line. Use the settings above, or the standalone binary.

### Options

Some rules take options. Each rule's README lists them. In golangci-lint they go under the rule's name in the same settings block. On the standalone binary they are `-<RULE>.<option>` flags. An option that takes several values takes a list in the settings, and is repeated on the command line. An option whose value has keys of its own, such as a `rule` of AZG014, is written out in the settings and given as JSON on the command line. Settings for a rule the pinned version does not have stop it from starting, so add them in the same change as the version bump.

```yaml
        settings:
          AZS004: {allow-extra-values: true}
          AZG005: {max-gap: 50}
```

```bash
azproviderlint -AZG005 -AZG005.max-gap=50 ./...
```

### Why bother with the plugin?

Building a custom binary is a one-time cost, and on a codebase the size of azurerm it pays off:

- **Loading the provider once, not twice.** Type-checking azurerm and its vendor tree takes minutes. A separate binary does it all over again. Inside golangci-lint it is shared, and the result cache makes warm re-runs fast.
- **One config, one output.** The path exclusions already in the provider's `.golangci.yml` (generated files, `/sdk/`, `third_party`) apply for free. So do SARIF, annotations, and `--new-from-rev`, which lets a rule be enforced on new code while a decade of existing findings is left alone.
- **`//nolint` works** alongside `//azignore`.
- **One pass for every provider linter.** [tfproviderlint-golangci](https://github.com/katbyte/tfproviderlint-golangci) wraps tfproviderlint as a module plugin too, so a custom binary can carry golangci-lint, tfproviderlint, and azproviderlint together: three tools doing three passes become one.

The standalone binary is still the right tool for a quick one-rule run, for editors that expect a plain `analysis` vet tool, and for developing new rules.
