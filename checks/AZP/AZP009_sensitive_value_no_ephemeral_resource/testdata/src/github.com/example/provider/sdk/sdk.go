// Package sdk is a minimal stand-in for azurerm's typed SDK registration types, for the analyzer tests.
package sdk

type Resource interface {
	ResourceType() string
}

type DataSource interface {
	ResourceType() string
}
