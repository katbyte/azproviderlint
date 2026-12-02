// Package schema is a minimal stub of the plugin SDK's helper/schema for the analyzer tests.
package schema

import "context"

type ValueType int

const (
	TypeInvalid ValueType = iota
	TypeBool
	TypeInt
	TypeFloat
	TypeString
	TypeList
	TypeMap
	TypeSet
)

type Schema struct {
	Type         ValueType
	Optional     bool
	Required     bool
	Computed     bool
	ForceNew     bool
	Sensitive    bool
	WriteOnly    bool
	Default      any
	ValidateFunc func(any, string) ([]string, []error)
	MaxItems     int
	MinItems     int
	Deprecated   string
	Elem         any
}

type ResourceIdentity struct{}

type Resource struct {
	Schema   map[string]*Schema
	Create   func(*ResourceData, any) error
	Read     func(*ResourceData, any) error
	Update   func(*ResourceData, any) error
	Delete   func(*ResourceData, any) error
	Identity *ResourceIdentity
}

type ResourceData struct{}

func (*ResourceData) Get(key string) any { return nil }

func (*ResourceData) GetOk(key string) (any, bool) { return nil, false }

func (*ResourceData) GetRawConfig() any { return nil }

func (*ResourceData) Set(key string, value any) error { return nil }

func (*ResourceData) HasChange(key string) bool { return false }

func (*ResourceData) HasChanges(keys ...string) bool { return false }

func (*ResourceData) Id() string { return "" }

func (*ResourceData) SetId(id string) {}

func (*ResourceData) IsNewResource() bool { return false }

func (*ResourceData) Context() context.Context { return nil }
