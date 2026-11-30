package migration

import "azn005/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"rg_name": {Type: pluginsdk.TypeString, Required: true},
	}
}
