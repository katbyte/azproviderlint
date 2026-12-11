// Package ephemeral is a minimal stub of the plugin framework's ephemeral package for the analyzer tests.
package ephemeral

import "context"

type MetadataRequest struct {
	ProviderTypeName string
}

type MetadataResponse struct {
	TypeName string
}

type EphemeralResource interface {
	Metadata(context.Context, MetadataRequest, *MetadataResponse)
}
