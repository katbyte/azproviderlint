// Package schema is a minimal stub of the plugin framework's resource schema for the analyzer tests.
package schema

type Attribute interface{}

type StringAttribute struct {
	Optional  bool
	Sensitive bool
}

type BoolAttribute struct{ Optional bool }
