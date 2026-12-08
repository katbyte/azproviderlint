## Unreleased

- `AZM004`: a state migration's file is now named for its versions alone, as in `v0_to_v1.go` - set `resource-prefix: true` to keep the resource's name in front ([#199](https://github.com/katbyte/azproviderlint/pull/199))
- `AZS015`: `line-break` can now be set for `functions`, `actions`, `ephemeral-resources` and `list-resources` on their own - `resources` no longer covers them ([#198](https://github.com/katbyte/azproviderlint/pull/198))
- add rule `AZT015`: resource groups in a test's Terraform that are not named `acctest` ([#208](https://github.com/katbyte/azproviderlint/pull/208))
- add rule `AZT016`: regions written out in a test's Terraform, or in the Go that fills it in ([#209](https://github.com/katbyte/azproviderlint/pull/209))
- add rule `AZT017`: `"${x}"` in a test's Terraform where `x` would do, with a fix ([#210](https://github.com/katbyte/azproviderlint/pull/210))
- add rule `AZT018`: an index written with a dot in a test's Terraform, as in `list.0.id`, with a fix ([#211](https://github.com/katbyte/azproviderlint/pull/211))
- add rule `AZT019`: comments in a test's Terraform that start with `//`, with a fix ([#212](https://github.com/katbyte/azproviderlint/pull/212))
- add rule `AZT020`: names in a test's Terraform that are not snake_case ([#213](https://github.com/katbyte/azproviderlint/pull/213))
- add rule `AZT021`: references written in quotes in a test's Terraform, as in `ignore_changes = ["tags"]`, with a fix ([#214](https://github.com/katbyte/azproviderlint/pull/214))
- add rule `AZT022`: tests that call `resource.Test` or `resource.ParallelTest` themselves ([#215](https://github.com/katbyte/azproviderlint/pull/215))
- `AZT006`: two configs with different names that hold the same Terraform are now reported too ([#216](https://github.com/katbyte/azproviderlint/pull/216))
- `AZT009`: a file a test's Terraform reads from a folder other than `testdata`, as in `templatefile("scripts/init.tftpl", {})`, is now looked for too ([#217](https://github.com/katbyte/azproviderlint/pull/217))
- add rule `AZT023`: resource groups in a test's Terraform whose name has no random part ([#218](https://github.com/katbyte/azproviderlint/pull/218))
- add rule `AZT024`: expiry dates written out in a test's Terraform, as in `expiry = "2026-12-31"` ([#219](https://github.com/katbyte/azproviderlint/pull/219))
- add rule `AZT025`: email addresses in a test's Terraform at a domain someone owns, such as `email.com`, with a fix ([#220](https://github.com/katbyte/azproviderlint/pull/220))
- add rule `AZT026`: a plain placeholder after a numbered one in a test's Terraform, as in `%d` after `%[1]d` ([#221](https://github.com/katbyte/azproviderlint/pull/221))
- add rule `AZT027`: names typed out again in a test's Terraform where a reference belongs, as in `resource_group_name = "acctestRG-%d"` ([#222](https://github.com/katbyte/azproviderlint/pull/222))
- add rule `AZT028`: workarounds in a test's Terraform with no comment saying why: sleeps, shell commands, `ignore_changes` and `prevent_deletion_if_contains_resources = false` ([#223](https://github.com/katbyte/azproviderlint/pull/223))
- add rule `AZT029`: tenant and subscription IDs written out in a test's Terraform ([#224](https://github.com/katbyte/azproviderlint/pull/224))
- add rule `AZT030`: test config functions that call each other for ever ([#225](https://github.com/katbyte/azproviderlint/pull/225))
- add rule `AZT031`: key vaults in a test's Terraform with purge protection on and a retention longer than 7 days, with a fix ([#226](https://github.com/katbyte/azproviderlint/pull/226))
- add rule `AZT032`: `depends_on` entries in a test's Terraform that name something the resource already refers to ([#227](https://github.com/katbyte/azproviderlint/pull/227))
- add rule `AZT033`: values written out again in a test's import config in place of taken from the first resource ([#228](https://github.com/katbyte/azproviderlint/pull/228))

## v0.20.0 (2026-12-02)

- add rule `AZS035`: text properties named for a secret, such as a password, key or connection string, that are not sensitive ([#162](https://github.com/katbyte/azproviderlint/pull/162), [#195](https://github.com/katbyte/azproviderlint/pull/195))
- `AZT012`: a data source's test is now checked too, for a test that checks no values or has an import step, with a fix ([#173](https://github.com/katbyte/azproviderlint/pull/173), [#194](https://github.com/katbyte/azproviderlint/pull/194), [#195](https://github.com/katbyte/azproviderlint/pull/195))
- add rule `AZR027`: write-only values read with `Get` or `HasChange`, which never see them ([#184](https://github.com/katbyte/azproviderlint/pull/184))
- add rule `AZR017`: long-running SDK calls made without their `ThenPoll` form ([#175](https://github.com/katbyte/azproviderlint/pull/175), [#195](https://github.com/katbyte/azproviderlint/pull/195))
- add rule `AZS030`: feature flags used inside a schema ([#157](https://github.com/katbyte/azproviderlint/pull/157), [#193](https://github.com/katbyte/azproviderlint/pull/193), [#194](https://github.com/katbyte/azproviderlint/pull/194))
- add rule `AZM003`: resources whose schema version does not follow from their state migrations, with a fix ([#154](https://github.com/katbyte/azproviderlint/pull/154), [#194](https://github.com/katbyte/azproviderlint/pull/194))
- add rule `AZM002`: state migration schemas taken from a shared function, or that turn on a feature flag ([#153](https://github.com/katbyte/azproviderlint/pull/153))
- add rule `AZM001`: fields in a state migration's schema that old state does not need, with a fix ([#152](https://github.com/katbyte/azproviderlint/pull/152))
- add rule `AZM004`: state migrations in a file not named for the versions they go between ([#155](https://github.com/katbyte/azproviderlint/pull/155), [#194](https://github.com/katbyte/azproviderlint/pull/194))
- `AZP008`: a message that starts with `failed` or `error` is now reported too ([#170](https://github.com/katbyte/azproviderlint/pull/170))
- add rule `AZR022`: locations not normalised on read, with a fix ([#174](https://github.com/katbyte/azproviderlint/pull/174), [#194](https://github.com/katbyte/azproviderlint/pull/194))
- add rule `AZR024`: creates that do not check for an existing resource first ([#181](https://github.com/katbyte/azproviderlint/pull/181), [#194](https://github.com/katbyte/azproviderlint/pull/194))
- add rule `AZR025`: reads of a resource with an identity that never set the identity ([#182](https://github.com/katbyte/azproviderlint/pull/182))
- add rule `AZS036`: model fields of a deprecated property that are not tagged `removedInNextMajorVersion`, with a fix ([#186](https://github.com/katbyte/azproviderlint/pull/186))
- add rule `AZG016`: an error must not be printed when it is nil ([#191](https://github.com/katbyte/azproviderlint/pull/191))

## v0.19.0 (2026-11-30)

- `AZR014`: the fix no longer leaves an unused variable behind, moving a read it no longer needs into the `if`, and takes out the `fmt` import when it removes the last use of it ([#143](https://github.com/katbyte/azproviderlint/pull/143), [#144](https://github.com/katbyte/azproviderlint/pull/144))
- `AZR007`: `Retry` and `RetryContext` are now reported too, as they should be a custom poller ([#134](https://github.com/katbyte/azproviderlint/pull/134))
- add rule `AZP008`: error messages not formatted correctly, such as starting with a capital or using a contraction, with fixes ([#133](https://github.com/katbyte/azproviderlint/pull/133))
- add rule `AZS024`: string properties the user sets that have no validation ([#128](https://github.com/katbyte/azproviderlint/pull/128), [#145](https://github.com/katbyte/azproviderlint/pull/145))
- add rule `AZS025`: number properties the user sets that have no validation ([#145](https://github.com/katbyte/azproviderlint/pull/145))
- `AZS029`: the write-only property rule, which was `AZS025` - change any `azignore` comment or setting that names it ([#145](https://github.com/katbyte/azproviderlint/pull/145))
- `AZS003`, `AZS009` and `AZS029`: properties and blocks a function hands back are checked too ([#146](https://github.com/katbyte/azproviderlint/pull/146))
- add rule `AZT012`: acceptance test steps that never check the resource exists, or are not followed by an import step ([#138](https://github.com/katbyte/azproviderlint/pull/138))
- add rule `AZG014`: imports of a package by one that is not allowed to, directly or through another package ([#148](https://github.com/katbyte/azproviderlint/pull/148), [#149](https://github.com/katbyte/azproviderlint/pull/149), [#150](https://github.com/katbyte/azproviderlint/pull/150))
- add rule `AZG015`: uses of a type by a package that is not allowed to ([#149](https://github.com/katbyte/azproviderlint/pull/149), [#150](https://github.com/katbyte/azproviderlint/pull/150))

## v0.18.0 (2026-11-27)

- add rule `AZR012`: creates that return the "already exists" error without asking whether the provider is set to overwrite ([#129](https://github.com/katbyte/azproviderlint/pull/129))
- add rule `AZS025`: write-only properties not tied to their version, or to the property they stand in for ([#131](https://github.com/katbyte/azproviderlint/pull/131))
- add rule `AZR015`: creates of a resource with an identity whose callback sets only the ID, with a fix ([#135](https://github.com/katbyte/azproviderlint/pull/135))
- add rule `AZT011`: acceptance test callbacks that poll with the context they are handed, which has no deadline ([#137](https://github.com/katbyte/azproviderlint/pull/137))
- add rule `AZR016`: updates that return after handling one changed property, so a second change in the same apply is never sent ([#140](https://github.com/katbyte/azproviderlint/pull/140))
- add rule `AZS022`: string properties that only take two values meaning on and off, such as `Enabled` and `Disabled` ([#126](https://github.com/katbyte/azproviderlint/pull/126))
- add rule `AZS023`: schema properties whose name starts with `is_`, such as `is_storage_enabled` ([#127](https://github.com/katbyte/azproviderlint/pull/127))
- add rule `AZT013`: acceptance test resource structs not named after the resource they test, such as `StorageAcctResource` for `azurerm_storage_account` ([#139](https://github.com/katbyte/azproviderlint/pull/139))
- add rule `AZR014`: ID parser errors wrapped in another message, with a fix ([#132](https://github.com/katbyte/azproviderlint/pull/132))
- add rule `AZR013`: raw config values read while planning with no `IsKnown` check, which panics when a value is not known yet ([#130](https://github.com/katbyte/azproviderlint/pull/130))

## v0.17.1 (2026-11-26)

- `AZS005`: in a framework attribute, `NestedObject` now goes after `DeprecationMessage`, with the other fields that say what it holds ([#124](https://github.com/katbyte/azproviderlint/pull/124))

## v0.17.0 (2026-11-25)

- add rule `AZS005`: schema properties whose fields are not written in the agreed order, such as `Computed` before `Optional` ([#116](https://github.com/katbyte/azproviderlint/pull/116))
- `AZS015`: line breaks can be reported in resource, property, list or set descriptions only ([#117](https://github.com/katbyte/azproviderlint/pull/117))
- `AZS003` and the description rules: state migration schemas are no longer reported, in a package named `migration` or `migrations` ([#118](https://github.com/katbyte/azproviderlint/pull/118))
- `AZG010`: aliases can be allowed by pattern, such as every alias ending in `Beta` ([#120](https://github.com/katbyte/azproviderlint/pull/120))
- `AZS010`: a type with a field named `ResourceType`, such as the acceptance tests' `TestData`, is no longer reported as a resource ([#118](https://github.com/katbyte/azproviderlint/pull/118))
- fixing with every rule on no longer skips a file, or stops it building, when two rules fix the same code ([#122](https://github.com/katbyte/azproviderlint/pull/122))
- `AZG008`: the fix no longer leaves brackets behind, and reading an element of a slice or string, such as `(*items)[0]`, is reported without one ([#123](https://github.com/katbyte/azproviderlint/pull/123))

## v0.16.0 (2026-11-24)

- add rule `AZS018`: resource and property descriptions with a note in them, such as `**Note:** ...` ([#105](https://github.com/katbyte/azproviderlint/pull/105))
- add rule `AZS019`: resource and property descriptions written as a question, such as `Should the Thing be enabled?` ([#108](https://github.com/katbyte/azproviderlint/pull/108))
- add rule `AZS020`: resource and property descriptions naming a resource or property the provider does not have, such as a property since renamed ([#112](https://github.com/katbyte/azproviderlint/pull/112))
- `AZS015`: a word with no space before a bracket, such as `size(in GB)`, is now reported ([#106](https://github.com/katbyte/azproviderlint/pull/106))
- `AZS017`: wordy phrases such as `or not` and `in order to` are now reported and shortened ([#109](https://github.com/katbyte/azproviderlint/pull/109))
- `AZS014`: a range or a length the schema does not check, such as `must be between 5 and 300 seconds`, is now reported, and more ways of listing values are recognised, such as `Acceptable values include ...` ([#110](https://github.com/katbyte/azproviderlint/pull/110))
- descriptions handed to a shared schema helper, such as `helpers.NameSchema("The name.")`, are now checked by every description rule ([#111](https://github.com/katbyte/azproviderlint/pull/111))
- `AZS014`: a read-only property described as something to set, such as `Whether to ...`, is now reported ([#111](https://github.com/katbyte/azproviderlint/pull/111))
- `AZS014`: value lists in the middle of a sentence, such as `..., possible values are a and b`, and more ways of saying what else must be set are recognised ([#111](https://github.com/katbyte/azproviderlint/pull/111))
- `AZS015`: a value in quotes where the docs use backticks, such as `"TemporaryDisk"`, is now reported ([#111](https://github.com/katbyte/azproviderlint/pull/111))
- `AZS014`: a list that says what each value means, such as `` `Regional` - all nodes in one region``, is no longer reported ([#113](https://github.com/katbyte/azproviderlint/pull/113))
- `AZS014`: removing `as defined below` no longer leaves words such as `which are` behind ([#113](https://github.com/katbyte/azproviderlint/pull/113))
- two rules fixing the same words no longer lose every fix in the file ([#113](https://github.com/katbyte/azproviderlint/pull/113))

## v0.15.1 (2026-11-23)

- re-release of v0.15.0, whose binaries were published without their build provenance ([#104](https://github.com/katbyte/azproviderlint/pull/104))

## v0.15.0 (2026-11-23)

- add rule `AZS017`: resource and property descriptions that open with `Specifies`, such as `Specifies the name` for `The name` ([#98](https://github.com/katbyte/azproviderlint/pull/98))
- `AZS014`: possible values, defaults and the like in the description of a read-only property are now reported and removed ([#102](https://github.com/katbyte/azproviderlint/pull/102))

## v0.14.0 (2026-11-22)

- add rule `AZP007`: links to pages that have moved, such as `docs.microsoft.com` to `learn.microsoft.com` ([#96](https://github.com/katbyte/azproviderlint/pull/96))
- add rule `AZS010`: resources, properties and blocks with no description ([#93](https://github.com/katbyte/azproviderlint/pull/93))
- add rule `AZS011`: resource and property descriptions left blank ([#87](https://github.com/katbyte/azproviderlint/pull/87))
- add rule `AZS012`: resource and property descriptions with `a` where `an` belongs, or the other way round ([#88](https://github.com/katbyte/azproviderlint/pull/88))
- add rule `AZS013`: resource and property descriptions with an acronym in the wrong case, such as `id` for `ID` ([#89](https://github.com/katbyte/azproviderlint/pull/89))
- add rule `AZS014`: resource and property descriptions that repeat the schema, such as `(Optional)`, the default or the possible values ([#92](https://github.com/katbyte/azproviderlint/pull/92))
- add rule `AZS015`: resource and property descriptions with punctuation mistakes, such as no capital, no full stop or a stray space ([#91](https://github.com/katbyte/azproviderlint/pull/91))
- add rule `AZS016`: resource and property descriptions with an Azure product name in lowercase, such as `function app` for `Function App` ([#97](https://github.com/katbyte/azproviderlint/pull/97))

## v0.13.0 (2026-11-15)

- add rule `AZP006`: a service's shared code in a package named `helper`, where the provider uses `helpers` ([#83](https://github.com/katbyte/azproviderlint/pull/83))
- add rule `AZR011`: typed resources and data sources with no `var _ sdk.Resource = ...` line ([#82](https://github.com/katbyte/azproviderlint/pull/82))
- add rule `AZT009`: tests naming a testdata file that is not there ([#79](https://github.com/katbyte/azproviderlint/pull/79))
- add rule `AZT010`: testdata files that no test names ([#79](https://github.com/katbyte/azproviderlint/pull/79))
- built with Go 1.26.11, which fixes CVE-2026-111943

## v0.12.0 (2026-10-09)

- add rule `AZT003`: tests named `TestAcc` that never run an acceptance test ([#64](https://github.com/katbyte/azproviderlint/pull/64))
- add rule `AZT004`: acceptance tests not named `TestAcc`, which acceptance runs skip ([#67](https://github.com/katbyte/azproviderlint/pull/67))
- add rule `AZT006`: update tests that never update anything ([#69](https://github.com/katbyte/azproviderlint/pull/69))
- add rule `AZT007`: a second `Acc` in an acceptance test's name ([#72](https://github.com/katbyte/azproviderlint/pull/72))
- add rule `AZT008`: acceptance tests in a file not named after their resource's file ([#73](https://github.com/katbyte/azproviderlint/pull/73))
- built with Go 1.26.9, which fixes CVE-2026-78667, CVE-2026-78669 and CVE-2026-97031

## v0.11.0 (2026-09-28)

- **breaking**: provider-wide rules move to a new `AZP` category: `AZS005` to `AZP002`, `AZS006` to `AZP003`, `AZS008` to `AZP004`, `AZR005` to `AZP005`; update ignore comments and settings ([#48](https://github.com/katbyte/azproviderlint/pull/48))
- add rule `AZG010`: import aliases that are not needed ([#62](https://github.com/katbyte/azproviderlint/pull/62))
- golangci settings: an option can take a list of values ([#62](https://github.com/katbyte/azproviderlint/pull/62))

## v0.10.0 (2026-09-24)

- add rule `AZG009`: enum pointers read with `pointer.From` and a cast, where `pointer.FromEnum` does both ([#60](https://github.com/katbyte/azproviderlint/pull/60))

## v0.9.0 (2026-09-22)

- update a dependency for CVE-2026-56864 and CVE-2026-56865; the linter was not affected, but the released binary now scans clean ([#50](https://github.com/katbyte/azproviderlint/pull/50))
- `AZR010`: an argument wrapped in extra parentheses is no longer missed
- `AZR003`: reads made through a renamed copy of the resource data are now reported
- `AZR003`/`AZR009`: a same-named function in another package is no longer mistaken for the resource's own
- `AZG008`: request bodies are recognised in more cases, so fewer unsafe fixes are offered
- `AZS009`: values set through a constant or a cast are now reported and fixed
- add rule `AZP001`: Microsoft docs links that force a language, such as `/en-us/`; starts the `AZP` category for provider-wide conventions ([#47](https://github.com/katbyte/azproviderlint/pull/47))

## v0.8.0 (2026-09-09)

- add rule `AZR010`: nil checks made before calling a flatten function, which should handle nil itself ([#46](https://github.com/katbyte/azproviderlint/pull/46))
- add rule `AZS009`: computed-only fields carrying settings that only apply to input ([#44](https://github.com/katbyte/azproviderlint/pull/44))
- add rule `AZR009`: log lines that only narrate a resource being created, read, updated or deleted ([#41](https://github.com/katbyte/azproviderlint/pull/41))
- `AZG008`: many more kinds of nil check are recognised, so fewer safe reads are reported ([#36](https://github.com/katbyte/azproviderlint/pull/36), [#37](https://github.com/katbyte/azproviderlint/pull/37), [#45](https://github.com/katbyte/azproviderlint/pull/45))
- `AZG008`: a nil check no longer counts once the pointer has been reassigned ([#37](https://github.com/katbyte/azproviderlint/pull/37))
- `AZG008`: values sent in a request body are reported without a fix, since the fix would send an empty value ([#36](https://github.com/katbyte/azproviderlint/pull/36))
- `AZG008`: no report where the code needs the original value, not a copy ([#36](https://github.com/katbyte/azproviderlint/pull/36), [#37](https://github.com/katbyte/azproviderlint/pull/37))
- `AZG002`: new `fix-pointer-copy` option chooses the fix for a copied pointer ([#35](https://github.com/katbyte/azproviderlint/pull/35))
- release: binaries are signed and carry build provenance ([#39](https://github.com/katbyte/azproviderlint/pull/39))

## v0.7.1 (2026-09-04)

- `AZG007`: an ignore comment on a literal's opening line covers the whole literal ([#33](https://github.com/katbyte/azproviderlint/pull/33))
- `AZG002`/`AZG005`/`AZG006`: no longer report where moving a call could change what the code does ([#34](https://github.com/katbyte/azproviderlint/pull/34))

## v0.7.0 (2026-09-03)

- add rule `AZG008`: pointers read without a nil check ([#31](https://github.com/katbyte/azproviderlint/pull/31))
- add rule `AZG007`: struct fields set to the value they would have anyway ([#24](https://github.com/katbyte/azproviderlint/pull/24))
- add rule `AZS008`: registration entries out of alphabetical order ([#23](https://github.com/katbyte/azproviderlint/pull/23))

## v0.6.0 (2026-09-02)

- add rule `AZG002`: a variable created only to take its address ([#29](https://github.com/katbyte/azproviderlint/pull/29))
- **breaking**: the old `AZG002` is renamed `AZV001`, as it checks validation messages; update ignore comments and settings ([#28](https://github.com/katbyte/azproviderlint/pull/28))
- plugin settings: `enable` and `disable` accept a whole category, such as `AZG`
- built with Go 1.26.8

## v0.5.1 (2026-09-02)

- `AZG005`/`AZG006`: no longer report where the fix could change the value used

## v0.5.0 (2026-09-02)

- `AZG005`: also reports a variable used once further down the same block ([#25](https://github.com/katbyte/azproviderlint/pull/25))
- `AZR008`: catches more ways of returning nil, maps included ([#27](https://github.com/katbyte/azproviderlint/pull/27))
- add rule `AZG006`: a variable used once, as an argument to a later call ([#26](https://github.com/katbyte/azproviderlint/pull/26))

## v0.4.0 (2026-09-01)

- add rule `AZR008`: flatten functions that return nil where an empty list is expected ([#22](https://github.com/katbyte/azproviderlint/pull/22))
- add rule `AZS007`: optional and computed fields without a comment saying why ([#20](https://github.com/katbyte/azproviderlint/pull/20))

## v0.3.2 (2026-08-28)

- `AZS004`: suggests the newer validation helper where the provider has it ([azurerm#33246](https://github.com/hashicorp/terraform-provider-azurerm/pull/33246)) ([#21](https://github.com/katbyte/azproviderlint/pull/21))

## v0.3.1 (2026-08-28)

- plugin settings: rule names match in any letter case ([#19](https://github.com/katbyte/azproviderlint/pull/19))
- `AZS004`: the suggested replacement for older SDK enums now compiles ([#19](https://github.com/katbyte/azproviderlint/pull/19))

## v0.3.0 (2026-08-27)

- ignore comments can carry a reason: `//azignore:AZR001 - why` ([#18](https://github.com/katbyte/azproviderlint/pull/18))
- add rule `AZG000`: ignore comments without a reason ([#18](https://github.com/katbyte/azproviderlint/pull/18))
- `AZS004`: also reports listed values the enum does not have; new `allow-missing-values` and `allow-extra-values` options ([#17](https://github.com/katbyte/azproviderlint/pull/17))
- `AZS006`: new `ignore-sensitive` option; ignore comments work on a single property ([#15](https://github.com/katbyte/azproviderlint/pull/15))
- add rule `AZR007`: `StateChangeConf` used where a custom poller should be ([#6](https://github.com/katbyte/azproviderlint/pull/6))

## v0.2.0 (2026-08-18)

- `AZT002`: only checks test files ([#13](https://github.com/katbyte/azproviderlint/pull/13))
- add rule `AZG003`: enum pointers made with a cast and `pointer.To`, where `pointer.ToEnum` does both ([#5](https://github.com/katbyte/azproviderlint/pull/5), [#10](https://github.com/katbyte/azproviderlint/pull/10))
- add rule `AZG004`: a nil check and read written out where `pointer.From` would do ([#5](https://github.com/katbyte/azproviderlint/pull/5), [#11](https://github.com/katbyte/azproviderlint/pull/11))
- add rule `AZG005`: a variable used once, on the very next line ([#12](https://github.com/katbyte/azproviderlint/pull/12))
- add rule `AZS002`: schema defaults of the wrong type, from tfproviderlint [#329](https://github.com/bflad/tfproviderlint/pull/329) ([#4](https://github.com/katbyte/azproviderlint/pull/4))
- add rule `AZS003`: blocks that can be left empty, from tfproviderlint [#236](https://github.com/bflad/tfproviderlint/pull/236) ([#4](https://github.com/katbyte/azproviderlint/pull/4))
- add rule `AZS004`: enum values listed by hand where the SDK already provides the list ([#7](https://github.com/katbyte/azproviderlint/pull/7))
- add rule `AZS005`: resources without a data source of the same name ([#8](https://github.com/katbyte/azproviderlint/pull/8))
- add rule `AZS006`: data sources missing properties their resource has ([#9](https://github.com/katbyte/azproviderlint/pull/9))
- built with Go 1.25.13, which fixes GO-2026-6218

## v0.1.0 (2026-08-07)

Initial release!

- add rule `AZG001`: an error assigned on one line and checked on the next, where one `if` would do
- add rule `AZS001`: model number fields that are not 64-bit
- the provider's script-based checks, rewritten as rules:
  - `AZG002`: error messages that call a format invalid without saying what is expected
  - `AZR001`: resource IDs set from a raw pointer, not a parsed ID
  - `AZR002`: one combined create and update, where two functions are expected
  - `AZR003`: config read inside a delete function
  - `AZC001`: clients created without an explicit endpoint
  - `AZR004`: resource IDs compared directly, not with `resourceids.Match`
  - `AZR005`: use of the unreleased case-insensitive segments flag
  - `AZD001`: data sources that clear their ID when nothing is found, where an error is expected
  - `AZD002`: data sources that mark themselves gone, where an error is expected
  - `AZR006`: a context taken without a timeout
  - `AZT001`: acceptance test files not in a `_test` package
  - `AZT002`: tests reading credentials from the environment
- release binaries for linux, macOS, windows, freebsd, openbsd and solaris
- a `version` command
- rules can be turned on and off in the golangci-lint plugin settings
