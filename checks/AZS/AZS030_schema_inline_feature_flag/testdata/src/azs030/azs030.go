package azs030

import (
	"azs030/features"
	"azs030/pluginsdk"
	"azs030/validation"
)

func flagged() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"version": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			Default: func() any { // want `Default is set by an inline function that turns on features\.FivePointOh\(\) - write what it will be, and set what it is now in one if block after the schema`
				if !features.FivePointOh() {
					return "1"
				}

				return "2"
			}(),
			ValidateFunc: func() pluginsdk.SchemaValidateFunc { // want `ValidateFunc is set by an inline function that turns on features\.SixPointOh\(\) - write what it will be, and set what it is now in one if block after the schema`
				if features.SixPointOh() {
					return validation.StringIsNotEmpty
				}

				return validation.StringIsNotWhiteSpace
			}(),
		},

		"scaling_enabled": func() *pluginsdk.Schema { // want `"scaling_enabled" is set by an inline function that turns on features\.FivePointOh\(\) - write what it will be, and set what it is now in one if block after the schema`
			out := &pluginsdk.Schema{Type: pluginsdk.TypeBool, Optional: true}
			if !features.FivePointOh() {
				out.Computed = true
			}

			return out
		}(),
	}
}

// what the schema will be, with what it is now set in one block after it
func right() map[string]*pluginsdk.Schema {
	args := map[string]*pluginsdk.Schema{
		"version": {
			Type:         pluginsdk.TypeString,
			Optional:     true,
			Default:      "2",
			ValidateFunc: validation.StringIsNotEmpty,
		},

		// an inline function that turns on no flag
		"size": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
			Default: func() any {
				return 1 + 1
			}(),
		},
	}

	if !features.FivePointOh() {
		args["version"].Default = "1"
	}

	return args
}

// a flag turned on inline somewhere that is not a schema
func elsewhere() map[string]bool {
	return map[string]bool{
		"five": func() bool { return features.FivePointOh() }(),
	}
}
