package azr020

import (
	"context"

	"azr020/pluginsdk"
	"azr020/sdk"
)

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Read:   resourceThingRead,

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Type:     pluginsdk.TypeString,
				Required: true,
				ForceNew: true,
			},

			"description": { // want `"description" is never set in read - set it into state there, so a change made outside Terraform is seen`
				Type:     pluginsdk.TypeString,
				Optional: true,
			},

			// set in a function the read uses
			"settings": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						// only the top level is checked
						"depth": {
							Type:     pluginsdk.TypeInt,
							Optional: true,
						},
					},
				},
			},

			"endpoint": { // want `"endpoint" is never set in read`
				Type:     pluginsdk.TypeString,
				Computed: true,
			},

			// the API does not hand a secret back, and a write-only value is never saved
			"password": {
				Type:      pluginsdk.TypeString,
				Optional:  true,
				Sensitive: true,
			},

			"password_wo": {
				Type:      pluginsdk.TypeString,
				Optional:  true,
				WriteOnly: true,
			},
		},
	}
}

// what a create sets does not count
func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	return d.Set("description", "")
}

func resourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	d.Set("name", "")

	return setSettings(d)
}

func setSettings(d *pluginsdk.ResourceData) error { return d.Set("settings", nil) }

// a name that cannot be read may be any of them
func dataSourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Read: dataSourceThingRead,

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Type:     pluginsdk.TypeString,
				Required: true,
			},

			"endpoint": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},
		},
	}
}

func dataSourceThingRead(d *pluginsdk.ResourceData, meta any) error {
	for name, value := range map[string]string{} {
		d.Set(name, value)
	}

	return nil
}

type ThingModel struct {
	Name        string          `tfschema:"name"`
	Description string          `tfschema:"description"`
	Size        int64           `tfschema:"size"`
	Settings    []SettingsModel `tfschema:"settings"`
	Endpoint    string          `tfschema:"endpoint"`
	Region      string          `tfschema:"region"`
}

type SettingsModel struct {
	Depth int64 `tfschema:"depth"`
}

type ThingResource struct{}

func (ThingResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
		},

		"description": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"size": { // want `"size" is never set in read - set it into state there, so a change made outside Terraform is seen`
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"depth": {
						Type:     pluginsdk.TypeInt,
						Optional: true,
					},
				},
			},
		},
	}
}

func (ThingResource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"region": { // want `"region" is never set in read`
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}

func (r ThingResource) Read() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			// where the model is written out, by assignment, and in a function the read uses
			state := ThingModel{
				Name: "thing",
			}

			state.Description = ""
			state.Endpoint = ""
			r.flatten(&state)

			return metadata.Encode(&state)
		},
	}
}

func (ThingResource) flatten(state *ThingModel) {
	state.Settings = []SettingsModel{{Depth: 1}}
}
