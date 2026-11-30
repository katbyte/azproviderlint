package migration

import "azn003/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"firewall_properties": {Type: pluginsdk.TypeString, Optional: true},
	}
}
