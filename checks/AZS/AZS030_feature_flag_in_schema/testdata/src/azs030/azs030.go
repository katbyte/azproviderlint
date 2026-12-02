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
			Default: func() any { // want `Default uses features\.FivePointOh\(\) inside the schema`
				if !features.FivePointOh() {
					return "1"
				}

				return "2"
			}(),
			ValidateFunc: func() pluginsdk.SchemaValidateFunc { // want `ValidateFunc uses features\.SixPointOh\(\) inside the schema`
				if features.SixPointOh() {
					return validation.StringIsNotEmpty
				}

				return validation.StringIsNotWhiteSpace
			}(),
		},

		// the flag used straight, with no function around it
		"size": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
			Computed: !features.FivePointOh(), // want `Computed uses features\.FivePointOh\(\) inside the schema - write what it will be, and set what it is now in one if block after the schema`
		},

		"scaling_enabled": func() *pluginsdk.Schema { // want `"scaling_enabled" uses features\.FivePointOh\(\) inside the schema`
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

		// an inline function that uses no flag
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

// the package's other functions are not version flags, and one is made to be used inside a schema
func notFlags() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"validate": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  features.EnhancedValidationEnabled(),
		},

		"old_name": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: features.DeprecatedInSixPointOh("`old_name` has been deprecated in favour of `name`"),
		},
	}
}

// a resource is not a property: its schema can be a function with the flag's block in it, and what it does on a change is not the schema
func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: func() map[string]*pluginsdk.Schema {
			args := map[string]*pluginsdk.Schema{
				"version": {Type: pluginsdk.TypeString, Optional: true, Default: "2"},
			}

			if !features.FivePointOh() {
				args["version"].Default = "1"
			}

			return args
		}(),

		CustomizeDiff: func() error {
			if !features.SixPointOh() {
				return nil
			}

			return nil
		},
	}
}

// a flag used somewhere that is not a schema
func elsewhere() map[string]bool {
	return map[string]bool{
		"five": func() bool { return features.FivePointOh() }(),
	}
}
