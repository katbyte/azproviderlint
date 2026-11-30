package azr023

import (
	"context"
	"errors"

	"azr023/pluginsdk"
	"azr023/response"
	"azr023/sdk"
)

func get() (any, error) { return nil, nil }

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceThingRead,
	}
}

func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error { return nil }

func resourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	resp, err := get()
	if err != nil {
		if response.WasNotFound(resp) {
			d.SetId("")

			return nil
		}

		return err
	}

	return nil
}

func resourceOther() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceOtherRead,
	}
}

func resourceOtherRead(d *pluginsdk.ResourceData, meta any) error { // want `this read never marks the resource as gone - when Azure no longer has it, call d\.SetId\(""\) and return nil`
	resp, err := get()
	if err != nil {
		if response.WasNotFound(resp) {
			return errors.New("thing was not found")
		}

		return err
	}

	// an ID that is not empty takes nothing out of state
	d.SetId("thing")

	return nil
}

// in a function the read uses
func resourceShared() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceSharedRead,
	}
}

func resourceSharedRead(d *pluginsdk.ResourceData, meta any) error { return fetch(d) }

func fetch(d *pluginsdk.ResourceData) error {
	d.SetId("")

	return nil
}

// a data source that finds nothing is an error
func dataSourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Read: dataSourceThingRead,
	}
}

func dataSourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	_, err := get()

	return err
}

type ThingResource struct{}

func (ThingResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

func (ThingResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			resp, err := get()
			if err != nil {
				if response.WasNotFound(resp) {
					return metadata.MarkAsGone("id")
				}

				return err
			}

			return nil
		},
	}
}

type OtherResource struct{}

func (OtherResource) Create() sdk.ResourceFunc { return sdk.ResourceFunc{} }

func (OtherResource) Read() sdk.ResourceFunc { // want `this read never marks the resource as gone - when Azure no longer has it, return metadata\.MarkAsGone\(id\)`
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			_, err := get()

			return err
		},
	}
}

type ThingDataSource struct{}

func (ThingDataSource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			_, err := get()

			return err
		},
	}
}
