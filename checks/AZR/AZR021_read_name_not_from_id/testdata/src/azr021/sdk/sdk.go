// Package sdk mirrors terraform-provider-azurerm's internal/sdk.
package sdk

import (
	"context"
	"time"

	"azr021/schema"
)

type ResourceFunc struct {
	Timeout time.Duration
	Func    func(ctx context.Context, metadata ResourceMetaData) error
}

type ResourceMetaData struct {
	ResourceData *schema.ResourceData
	Client       any
}

func (ResourceMetaData) Decode(into any) error { return nil }

func (ResourceMetaData) Encode(from any) error { return nil }

func (ResourceMetaData) MarkAsGone(id any) error { return nil }

func (ResourceMetaData) ResourceRequiresImport(resourceType string, id any) error { return nil }

func (ResourceMetaData) SetID(id any) {}
