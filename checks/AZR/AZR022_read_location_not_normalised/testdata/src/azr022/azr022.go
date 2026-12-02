package azr022

import (
	"context"

	"azr022/location"
	"azr022/pluginsdk"
	"azr022/pointer"
	"azr022/sdk"
)

type apiModel struct {
	Location     *string
	HomeLocation string
}

func get() apiModel { return apiModel{} }

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceThingRead,
	}
}

func resourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	model := get()

	d.Set("location", model.Location)               // want `location is saved as the API returned it - normalise it with location\.NormalizeNilable`
	d.Set("location", pointer.From(model.Location)) // want `location is saved as the API returned it - normalise it with location\.NormalizeNilable`
	d.Set("location", model.HomeLocation)           // want `location is saved as the API returned it - normalise it with location\.Normalize`
	d.Set("location", *model.Location)              // want `location is saved as the API returned it - normalise it with location\.Normalize`

	d.Set("location", location.NormalizeNilable(model.Location))
	d.Set("location", location.Normalize(model.HomeLocation))

	// a variable holds whatever was put in it earlier, and a constant is not from the API
	where := location.NormalizeNilable(model.Location)
	d.Set("location", where)
	d.Set("location", "global")

	// another property
	d.Set("name", model.HomeLocation)

	return nil
}

// what is sent is another check's to read
func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	d.Set("location", get().Location)

	return nil
}

type ThingModel struct {
	Name     string `tfschema:"name"`
	Location string `tfschema:"location"`

	// named for a location, but not the property
	HomeLocation string `tfschema:"home_location"`
}

type ThingResource struct{}

func (ThingResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			model := get()

			state := ThingModel{
				Name:     "thing",
				Location: pointer.From(model.Location), // want `location is saved as the API returned it - normalise it with location\.NormalizeNilable`
			}

			state.Location = model.HomeLocation // want `location is saved as the API returned it - normalise it with location\.Normalize`
			state.Location = location.NormalizeNilable(model.Location)
			state.HomeLocation = model.HomeLocation

			return metadata.Encode(&state)
		},
	}
}

func (ThingResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			state := ThingModel{Location: get().HomeLocation}

			return metadata.Encode(&state)
		},
	}
}
