package custom

import "azn003/pluginsdk"

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"network_settings": {Type: pluginsdk.TypeString, Optional: true}, // want `"network_settings" ends in a word that adds nothing - name it "network"`

			"contact_details": {Type: pluginsdk.TypeString, Optional: true}, // want `"contact_details" ends in a word that adds nothing - name it "contact"`

			// the built-in word is not kept once any is set
			"firewall_properties": {Type: pluginsdk.TypeString, Optional: true},
		},
	}
}
