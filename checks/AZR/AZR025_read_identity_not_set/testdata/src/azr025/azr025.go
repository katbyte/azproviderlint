package azr025

import (
	"context"

	"azr025/pluginsdk"
	"azr025/schema"
	"azr025/sdk"
)

type thingId struct{}

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create:   resourceThingCreate,
		Read:     resourceThingRead,
		Identity: &schema.ResourceIdentity{},
	}
}

// the create's is not the read's
func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	return pluginsdk.SetResourceIdentityData(d, &thingId{})
}

func resourceThingRead(d *pluginsdk.ResourceData, meta any) error { // want `this resource has an identity that its read never sets - call pluginsdk\.SetResourceIdentityData\(d, id\)`
	return d.Set("name", "")
}

func resourceOther() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Read:     resourceOtherRead,
		Identity: &schema.ResourceIdentity{},
	}
}

func resourceOtherRead(d *pluginsdk.ResourceData, meta any) error {
	return pluginsdk.SetResourceIdentityData(d, &thingId{})
}

// in a function the read uses
func resourceShared() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Read:     resourceSharedRead,
		Identity: &schema.ResourceIdentity{},
	}
}

func resourceSharedRead(d *pluginsdk.ResourceData, meta any) error { return setAll(d) }

func setAll(d *pluginsdk.ResourceData) error {
	return pluginsdk.SetResourceIdentityData(d, &thingId{})
}

// a resource with no identity has none to set
func resourcePlain() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Read:     resourcePlainRead,
		Identity: nil,
	}
}

func resourcePlainRead(d *pluginsdk.ResourceData, meta any) error { return nil }

type ThingResource struct{}

func (ThingResource) Identity() any { return &thingId{} }

func (ThingResource) Read() sdk.ResourceFunc { // want `this resource has an identity that its read never sets - call pluginsdk\.SetResourceIdentityData\(metadata\.ResourceData, id\)`
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			return metadata.Encode(&struct{}{})
		},
	}
}

type OtherResource struct{}

func (OtherResource) Identity() any { return &thingId{} }

func (OtherResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, &thingId{}); err != nil {
				return err
			}

			return metadata.Encode(&struct{}{})
		},
	}
}

type PlainResource struct{}

func (PlainResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error { return nil },
	}
}
