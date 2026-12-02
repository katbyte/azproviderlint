// Package schema is a minimal stub of the plugin SDK's helper/schema for the analyzer tests.
package schema

type StateUpgrader struct{ Version int }

type Resource struct {
	SchemaVersion  int
	StateUpgraders []StateUpgrader
	MigrateState   func()
}
