package migration

import "azs035/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"admin_password": {Type: pluginsdk.TypeString, Required: true},
	}
}
