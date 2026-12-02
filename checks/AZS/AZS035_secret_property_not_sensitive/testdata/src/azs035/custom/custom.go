package custom

import "azs035/pluginsdk"

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"primary_access_key": {Type: pluginsdk.TypeString, Computed: true}, // want `"primary_access_key" is named for a secret but is not sensitive - set Sensitive: true`

			"sas_token": {Type: pluginsdk.TypeString, Optional: true}, // want `"sas_token" is named for a secret but is not sensitive - set Sensitive: true`

			"key_name": {Type: pluginsdk.TypeString, Optional: true},

			// the built-in names are not kept once any is set
			"admin_password":    {Type: pluginsdk.TypeString, Required: true},
			"connection_string": {Type: pluginsdk.TypeString, Optional: true},
		},
	}
}
