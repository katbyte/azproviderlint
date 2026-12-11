// Package schema is a minimal stub of the plugin framework's datasource/schema for the analyzer tests.
package schema

type Attribute interface{ isAttribute() }

type Schema struct {
	Attributes map[string]Attribute
}

type StringAttribute struct {
	Required           bool
	Optional           bool
	Computed           bool
	Sensitive          bool
	WriteOnly          bool
	DeprecationMessage string
}

func (StringAttribute) isAttribute() {}
