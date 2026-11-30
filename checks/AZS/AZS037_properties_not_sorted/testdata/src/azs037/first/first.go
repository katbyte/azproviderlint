package first

import "azs037/pluginsdk"

// with -first=virtual_network_id
func child() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"virtual_network_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"address_prefix": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"zone": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"size": { // want `"size" is out of order - required properties are sorted A-Z, so it goes before "zone"`
			Type:     pluginsdk.TypeInt,
			Required: true,
		},
	}
}
