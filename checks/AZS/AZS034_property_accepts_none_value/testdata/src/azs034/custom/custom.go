package custom

import (
	"azs034/pluginsdk"
	"azs034/validation"
)

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"mode": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Disabled", "NotSet", "Unspecified", "Enabled"}, false), // want `"mode" accepts "NotSet" - leave the property out to mean it` `"mode" accepts "Unspecified" - leave the property out to mean it`
			},

			// the built-in values are not kept once any is set
			"caching": {
				Type:         pluginsdk.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"None", "ReadOnly"}, false),
			},
		},
	}
}
