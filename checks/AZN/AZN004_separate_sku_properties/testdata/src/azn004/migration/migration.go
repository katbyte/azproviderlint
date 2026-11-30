package migration

import "azn004/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"sku_name": {Type: pluginsdk.TypeString, Required: true},
	}
}
