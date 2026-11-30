package azr019

import (
	"context"

	"azr019/pluginsdk"
	"azr019/sdk"
)

func send(payload ...any) error { return nil }

func forceNew() bool { return true }

func resourceThing() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Update: resourceThingUpdate,

		Schema: map[string]*pluginsdk.Schema{
			"name": {
				Type:     pluginsdk.TypeString,
				Required: true,
				ForceNew: true,
			},

			"description": {
				Type:     pluginsdk.TypeString,
				Optional: true,
			},

			"size": { // want `"size" can be changed in place but update never looks at it - handle it there, or set ForceNew`
				Type:     pluginsdk.TypeInt,
				Optional: true,
			},

			// read in a function the update uses
			"mode": {
				Type:     pluginsdk.TypeString,
				Optional: true,
			},

			// named as the start of a path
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

			// not the user's to set
			"endpoint": {
				Type:     pluginsdk.TypeString,
				Computed: true,
			},

			// may be true
			"zone": {
				Type:     pluginsdk.TypeString,
				Optional: true,
				ForceNew: forceNew(),
			},
		},
	}
}

func resourceThingCreate(d *pluginsdk.ResourceData, meta any) error {
	return send(d.Get("size"))
}

func resourceThingUpdate(d *pluginsdk.ResourceData, meta any) error {
	if d.HasChange("description") {
		return send(d.Get("description"))
	}

	if d.HasChange("settings.0.depth") {
		return send()
	}

	return send(expandMode(d))
}

func expandMode(d *pluginsdk.ResourceData) any { return d.Get("mode") }

// the schema is given by a function
func resourceOther() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Update: resourceOtherUpdate,
		Schema: resourceOtherSchema(),
	}
}

func resourceOtherSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"description": { // want `"description" can be changed in place but update never looks at it`
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
	}
}

func resourceOtherUpdate(d *pluginsdk.ResourceData, meta any) error { return nil }

// with no update there is nothing to read; the plugin SDK refuses the resource itself
func resourceFixed() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Create: resourceThingCreate,
		Schema: map[string]*pluginsdk.Schema{
			"description": {
				Type:     pluginsdk.TypeString,
				Optional: true,
			},
		},
	}
}

type ThingModel struct {
	Name        string          `tfschema:"name"`
	Description string          `tfschema:"description"`
	Size        int64           `tfschema:"size"`
	Mode        string          `tfschema:"mode"`
	Settings    []SettingsModel `tfschema:"settings"`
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

		"size": { // want `"size" can be changed in place but update never looks at it - handle it there, or set ForceNew`
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"mode": {
			Type:     pluginsdk.TypeString,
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

func (ThingResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			var config ThingModel
			if err := metadata.Decode(&config); err != nil {
				return err
			}

			// by its field, by its name, and in a function the update uses
			if err := send(config.Description); err != nil {
				return err
			}

			if metadata.ResourceData.HasChange("mode") {
				return send()
			}

			return send(expandSettings(config))
		},
	}
}

func expandSettings(config ThingModel) any { return config.Settings }
