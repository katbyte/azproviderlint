package azr018

import (
	"context"

	"azr018/pluginsdk"
	"azr018/sdk"
	"azr018/things"
)

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Update: resourceThingUpdate,
	}
}

func resourceThingUpdate(d *pluginsdk.ResourceData, meta any) error {
	client := things.Client{}

	if err := client.Get(d.Context(), d.Id()); err != nil {
		return err
	}

	if err := client.UpdateThenPoll(d.Context(), d.Id(), nil); err != nil { // want `UpdateThenPoll sends a PATCH, which cannot clear a value taken out of the config - use the PUT, or say why not in a comment: // PATCH is used here because \.\.\.`
		return err
	}

	// PATCH is used here because the PUT takes the tags away from the things under this one
	return client.UpdateTags(d.Context(), d.Id(), nil)
}

// a create has nothing to clear
func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	return things.Client{}.Update(d.Context(), d.Id(), nil)
}

type ThingResource struct{}

func (ThingResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := things.Client{}

			// all fields in a PATCH model are pointers
			payload := struct{}{}

			return client.Update(ctx, "", payload) // want `Update sends a PATCH, which cannot clear a value taken out of the config`
		},
	}
}

type OtherResource struct{}

// PATCH is used for this resource because its API has no PUT.
func (OtherResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			return things.Client{}.UpdateThenPoll(ctx, "", nil)
		},
	}
}

type PutResource struct{}

func (PutResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := things.Client{}
			if err := client.CreateOrUpdateThenPoll(ctx, "", nil); err != nil {
				return err
			}

			// a function of the package's own is where its reason would be
			return patchTags(ctx)
		},
	}
}

func patchTags(ctx context.Context) error {
	return things.Client{}.UpdateTags(ctx, "", nil)
}
