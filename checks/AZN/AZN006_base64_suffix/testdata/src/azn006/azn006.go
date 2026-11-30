package azn006

import (
	fwschema "azn006/framework/schema"
	"azn006/pluginsdk"
	"azn006/stringvalidator"
	"azn006/validation"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"certificate": { // want `"certificate" is checked as base64 - name it "certificate_base64"`
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsBase64,
		},

		"certificate_base64": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsBase64,
		},

		// among other checks, and by a provider's own
		"custom_data": { // want `"custom_data" is checked as base64 - name it "custom_data_base64"`
			Type:         pluginsdk.TypeString,
			Optional:     true,
			ValidateFunc: validation.All(validation.StringIsNotEmpty, validation.Base64EncodedString),
		},

		// checked for something else, or not at all
		"public_key":   {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validation.StringIsNotEmpty},
		"content":      {Type: pluginsdk.TypeString, Optional: true},
		"base64":       {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validation.StringIsBase64},
		"from_helper":  encoded(),
		"base64_value": {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validation.StringIsBase64}, // want `"base64_value" is checked as base64 - name it "base64_value_base64"`
	}

	out["script"] = &pluginsdk.Schema{ // want `"script" is checked as base64 - name it "script_base64"`
		Type:         pluginsdk.TypeString,
		Optional:     true,
		ValidateFunc: validation.StringIsBase64,
	}

	return &pluginsdk.Resource{Schema: out}
}

// a schema that comes from a function cannot be read for how it is checked
func encoded() *pluginsdk.Schema {
	return &pluginsdk.Schema{Type: pluginsdk.TypeString, ValidateFunc: validation.StringIsBase64}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"payload": fwschema.StringAttribute{Optional: true, Validators: []any{stringvalidator.IsBase64()}}, // want `"payload" is checked as base64 - name it "payload_base64"`

		"payload_base64": fwschema.StringAttribute{Optional: true, Validators: []any{stringvalidator.IsBase64()}},

		"comment": fwschema.StringAttribute{Optional: true, Validators: []any{stringvalidator.LengthAtLeast(1)}},
	}
}
