package azs034

import (
	fwschema "azs034/framework/schema"
	"azs034/pluginsdk"
	"azs034/sdk"
	"azs034/stringvalidator"
	"azs034/validation"
)

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"shutdown_on_idle": {
				Type:     pluginsdk.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					string(sdk.ShutdownOnIdleModeNone), // want `"shutdown_on_idle" accepts "None" - leave the property out to mean it`
					string(sdk.ShutdownOnIdleModeUserAbsence),
					string(sdk.ShutdownOnIdleModeLowUsage),
				}, false),
			},

			"caching": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.Any(validation.StringInSlice([]string{"off", "ReadOnly", "DEFAULT"}, true)), // want `"caching" accepts "off" - leave the property out to mean it` `"caching" accepts "DEFAULT" - leave the property out to mean it`
			},

			"mode": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"UserAbsence", "LowUsage", "NoneOfTheAbove", "Offline"}, false),
			},

			// a value that is turned away, and values that cannot be read
			"tier": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringNotInSlice([]string{"None"}, false),
			},

			"idle_mode": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(sdk.PossibleValuesForShutdownOnIdleMode(), false),
			},

			// a value it is given when left out says nothing about what it accepts
			"default_action": {
				Type:     pluginsdk.TypeString,
				Optional: true,
				Default:  "None",
			},
		},
	}
}

func shared() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:         pluginsdk.TypeString,
		Optional:     true,
		ValidateFunc: validation.StringInSlice([]string{"Default", "Premium"}, false), // want `property accepts "Default" - leave the property out to mean it`
	}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"priority": fwschema.StringAttribute{
			Optional:   true,
			Validators: []any{stringvalidator.OneOf("None", "High")}, // want `"priority" accepts "None" - leave the property out to mean it`
		},

		"zone": fwschema.StringAttribute{
			Optional:   true,
			Validators: []any{stringvalidator.NoneOf("None", "Off")},
		},
	}
}
