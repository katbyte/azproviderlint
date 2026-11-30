package azr021

import (
	"context"

	"azr021/pluginsdk"
	"azr021/pointer"
	"azr021/sdk"
	"azr021/things"
)

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceThingRead,
	}
}

func resourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	id, err := things.ParseThingID(d.Id())
	if err != nil {
		return err
	}

	resp := things.Get(*id)

	d.Set("name", id.ThingName)
	d.Set("resource_group_name", id.ResourceGroupName)

	d.Set("name", resp.Model.Name)                         // want `"name" is taken from the API's response - take it from the ID, which holds it as Terraform was given it`
	d.Set("resource_group_name", resp.Model.ResourceGroup) // want `"resource_group_name" is taken from the API's response - take it from the ID, which holds it as Terraform was given it`

	if model := resp.Model; model != nil {
		d.Set("name", pointer.From(model.Name)) // want `"name" is taken from the API's response`
		d.Set("name", *model.Name)              // want `"name" is taken from the API's response`

		// only the ID has these to give
		d.Set("description", model.Properties.Description)
		d.Set("display_name", model.Name)
	}

	// what the config holds, or a variable, cannot be told from here
	d.Set("name", d.Get("name"))
	name := id.ThingName
	d.Set("name", name)

	return nil
}

// what is sent is not what is saved
func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	return d.Set("name", things.Get(things.ThingId{}).Model.Name)
}

type ThingModel struct {
	Name              string `tfschema:"name"`
	ResourceGroupName string `tfschema:"resource_group_name"`
	DisplayName       string `tfschema:"display_name"`
}

type ThingResource struct{}

func (ThingResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			id, err := things.ParseThingID(metadata.ResourceData.Id())
			if err != nil {
				return err
			}

			model := things.Get(*id).Model

			state := ThingModel{
				Name:              pointer.From(model.Name), // want `"name" is taken from the API's response`
				ResourceGroupName: id.ResourceGroupName,
				DisplayName:       pointer.From(model.Name),
			}

			state.ResourceGroupName = model.ResourceGroup // want `"resource_group_name" is taken from the API's response`
			state.Name = id.ThingName

			// one of the provider's own models
			earlier := ThingModel{}
			state.Name = earlier.Name

			return metadata.Encode(&state)
		},
	}
}
