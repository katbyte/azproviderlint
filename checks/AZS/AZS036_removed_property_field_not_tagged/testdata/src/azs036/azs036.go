package azs036

import "azs036/pluginsdk"

func nextMajor() bool { return false }

type ThingModel struct {
	Name               string          `tfschema:"name"`
	EnableCompression  bool            `tfschema:"enable_compression"` // want `"enable_compression" is deprecated, so its field must be tagged removedInNextMajorVersion - without it the field is still decoded once the property is gone`
	CompressionEnabled bool            `tfschema:"compression_enabled"`
	Tier               string          `json:"tier" tfschema:"tier"` // want `"tier" is deprecated, so its field must be tagged removedInNextMajorVersion`
	Size               int64           `tfschema:"size,removedInNextMajorVersion"`
	Settings           []SettingsModel `tfschema:"settings"`
}

type SettingsModel struct {
	Mode    string `tfschema:"mode"`
	OldMode string `tfschema:"old_mode"` // want `"old_mode" is deprecated, so its field must be tagged removedInNextMajorVersion`
}

type ThingResource struct{}

func (ThingResource) ModelObject() any { return &ThingModel{} }

func (ThingResource) Arguments() map[string]*pluginsdk.Schema {
	args := map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"compression_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},

		"size": {
			Type:       pluginsdk.TypeInt,
			Optional:   true,
			Deprecated: "`size` has been deprecated and will be removed in v5.0 of the AzureRM Provider",
		},

		"settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: settingsSchema(),
			},
		},
	}

	if !nextMajor() {
		args["enable_compression"] = &pluginsdk.Schema{
			Type:       pluginsdk.TypeBool,
			Optional:   true,
			Deprecated: "`enable_compression` has been deprecated in favour of `compression_enabled` and will be removed in v5.0 of the AzureRM Provider",
		}

		args["tier"] = &pluginsdk.Schema{
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`tier` has been deprecated and will be removed in v5.0 of the AzureRM Provider",
		}
	}

	return args
}

// a block's properties, in a function the schema uses
func settingsSchema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"mode": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"old_mode": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`old_mode` has been deprecated in favour of `mode` and will be removed in v5.0 of the AzureRM Provider",
		},
	}
}

// another resource's property of the same name is not deprecated
type OtherModel struct {
	Tier string `tfschema:"tier"`
}

type OtherResource struct{}

func (OtherResource) ModelObject() any { return &OtherModel{} }

func (OtherResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"tier": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
	}
}
