package azr027

import (
	"context"

	"azr027/pluginsdk"
	"azr027/sdk"
)

func send(payload ...any) error { return nil }

type ThingModel struct {
	Password          string `tfschema:"password"`
	PasswordWO        string `tfschema:"password_wo"` // want `"password_wo" is write-only, so this field is always empty - remove it, and read the value with pluginsdk\.GetWriteOnly`
	PasswordWOVersion int64  `tfschema:"password_wo_version"`
}

type ThingResource struct{}

func (ThingResource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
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

		"password_wo_version": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"key_wo": {
						Type:      pluginsdk.TypeString,
						Optional:  true,
						WriteOnly: true,
					},

					// named like one, but kept
					"token_wo": {
						Type:      pluginsdk.TypeString,
						Optional:  true,
						WriteOnly: false,
					},
				},
			},
		},
	}
}

func (ThingResource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			d := metadata.ResourceData

			password, err := pluginsdk.GetWriteOnly(d, "password_wo", nil)
			if err != nil {
				return err
			}

			return send(password, d.Get("password"), d.Get("password_wo_version"), d.Get("settings.0.token_wo"))
		},
	}
}

func (ThingResource) Update() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			d := metadata.ResourceData

			if d.HasChange("password_wo") { // want `"password_wo" is write-only, so HasChange never sees it change - ask about "password_wo_version"`
				return send(d.Get("password_wo")) // want `"password_wo" is write-only, so Get always gives it empty - read it with pluginsdk\.GetWriteOnly`
			}

			if d.HasChanges("password", "password_wo") { // want `"password_wo" is write-only, so HasChanges never sees it change - ask about "password_wo_version"`
				return send()
			}

			if key, ok := d.GetOk("settings.0.key_wo"); ok { // want `"key_wo" is write-only, so GetOk always gives it empty - read it with pluginsdk\.GetWriteOnly`
				return send(key)
			}

			if d.HasChanges("password", "password_wo_version") {
				return send()
			}

			return nil
		},
	}
}
