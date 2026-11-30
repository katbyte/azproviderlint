package migration

import "azs033/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"webhook_uris": {
			Type:     pluginsdk.TypeList,
			Required: true,
			Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
		},
	}
}
