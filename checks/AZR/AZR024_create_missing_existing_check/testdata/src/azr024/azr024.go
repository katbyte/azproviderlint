package azr024

import (
	"context"

	"azr024/helpers"
	"azr024/pluginsdk"
	"azr024/response"
	"azr024/sdk"
	"azr024/tf"
)

func get() (any, error) { return nil, nil }

func send() error { return nil }

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceThingRead,
		Update: resourceThingUpdate,
	}
}

func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	existing, err := get()
	if err != nil && !response.WasNotFound(existing) {
		return err
	}
	if !response.WasNotFound(existing) {
		return tf.ImportAsExistsError("azurerm_thing", "id")
	}

	return send()
}

// only a create can take over something that is already there
func resourceThingRead(d *pluginsdk.ResourceData, meta any) error { return nil }

func resourceThingUpdate(d *pluginsdk.ResourceData, meta any) error { return send() }

func resourceOther() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceOtherCreate,
	}
}

func resourceOtherCreate(d *pluginsdk.ResourceData, meta any) error { // want `this create never checks whether the resource already exists - look it up first, and when it is there return tf\.ImportAsExistsError\(\.\.\.\)`
	return send()
}

// one function for create and update, with the check in a function it uses
func resourceShared() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceSharedCreateUpdate,
		Update: resourceSharedCreateUpdate,
	}
}

func resourceSharedCreateUpdate(d *pluginsdk.ResourceData, meta any) error {
	if d.IsNewResource() {
		if err := requireNew(); err != nil {
			return err
		}
	}

	return send()
}

func requireNew() error { return tf.ImportAsExistsError("azurerm_thing", "id") }

type ThingResource struct{}

func (ThingResource) Create() sdk.ResourceFunc { // want Create:"asksForImport"
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			existing, err := get()
			if err != nil && !response.WasNotFound(existing) {
				return err
			}
			if !response.WasNotFound(existing) {
				return metadata.ResourceRequiresImport("azurerm_thing", "id")
			}

			return send()
		},
	}
}

func (ThingResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error { return send() },
	}
}

type OtherResource struct{}

func (OtherResource) Create() sdk.ResourceFunc { // want `this create never checks whether the resource already exists - look it up first, and when it is there return metadata\.ResourceRequiresImport\(r\.ResourceType\(\), id\)`
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error { return send() },
	}
}

// a create handed whole to a function in another package checks when that function does
func resourceVariable() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceVariableCreate,
	}
}

func resourceVariableCreate(d *pluginsdk.ResourceData, meta any) error {
	return helpers.CreateVariable("bool")
}

func resourceUnchecked() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceUncheckedCreate,
	}
}

func resourceUncheckedCreate(d *pluginsdk.ResourceData, meta any) error { // want `this create never checks whether the resource already exists`
	return helpers.CreateUnchecked("bool")
}

// and so does one built on a type the family of resources shares
type AssignmentResource struct{ base helpers.Base }

func (r AssignmentResource) Create() sdk.ResourceFunc { // want Create:"asksForImport"
	return r.base.CreateFunc("azurerm_assignment")
}
