package migration

import "azn002/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"sampling_percent": {Type: pluginsdk.TypeInt, Optional: true},
	}
}
