package azr026

import (
	"azr026/pluginsdk"
	"azr026/sdk"
)

type thingId struct{}

type ThingResource struct{} // want `ThingResource has no resource identity - add an Identity method that returns its ID type, and set the identity in create and read`

func (ThingResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

func (ThingResource) Read() sdk.ResourceFunc { return sdk.ResourceFunc{} }

type OtherResource struct{}

func (OtherResource) Identity() any { return &thingId{} }

func (OtherResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

// methods on a pointer
type PointerResource struct{} // want `PointerResource has no resource identity`

func (*PointerResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

// an identity from a type it is built on
type base struct{}

func (base) Identity() any { return &thingId{} }

type BuiltResource struct{ base }

func (BuiltResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

// a data source has no create, and nothing to import
type ThingDataSource struct{}

func (ThingDataSource) Read() sdk.ResourceFunc { return sdk.ResourceFunc{} }

// a resource that is not typed is not this check's
func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: func(d *pluginsdk.ResourceData, meta any) error { return nil },
	}
}
