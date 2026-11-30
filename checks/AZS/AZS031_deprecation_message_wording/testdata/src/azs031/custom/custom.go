package custom

import "azs031/pluginsdk"

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"old_name": {
				Type:       pluginsdk.TypeString,
				Optional:   true,
				Deprecated: "Deprecated: use `name`.",
			},

			"old_size": {
				Type:       pluginsdk.TypeInt,
				Optional:   true,
				Deprecated: "Removed in the next major version.",
			},

			// the built-in wording is one more pattern, and is not kept once any is set
			"old_tier": {
				Type:       pluginsdk.TypeString,
				Optional:   true,
				Deprecated: "`old_tier` has been deprecated in favour of `tier` and will be removed in v6.0 of the AzureRM Provider", // want "deprecation message matches none of the patterns it may"
			},
		},
	}
}
