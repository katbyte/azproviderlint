// Package schema is a minimal stub of the plugin framework's resource schema for the analyzer tests.
package schema

type Attribute interface{}

type Block interface{}

type StringAttribute struct {
	Required   bool
	Optional   bool
	Computed   bool
	Sensitive  bool
	Validators []any
}

type Int64Attribute struct {
	Required bool
	Optional bool
	Computed bool
}

type Float64Attribute struct {
	Required bool
	Optional bool
	Computed bool
}

type BoolAttribute struct {
	Required bool
	Optional bool
	Computed bool
}

type ListNestedBlock struct{ Attributes map[string]Attribute }
