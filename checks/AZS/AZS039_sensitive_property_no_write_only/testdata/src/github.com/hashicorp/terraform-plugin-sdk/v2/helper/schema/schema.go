// Package schema is a minimal stub of the plugin SDK's helper/schema for the analyzer tests.
package schema

type ValueType int

const (
	TypeInvalid ValueType = iota
	TypeString
	TypeList
)

type Schema struct {
	Type       ValueType
	Required   bool
	Optional   bool
	Computed   bool
	Sensitive  bool
	WriteOnly  bool
	Deprecated string
	Elem       any
}

type Resource struct {
	Schema map[string]*Schema
}

type Provider struct {
	Schema map[string]*Schema
}
