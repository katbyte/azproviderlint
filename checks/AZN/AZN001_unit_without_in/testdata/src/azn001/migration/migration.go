package migration

import "azn001/pluginsdk"

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"timeout_seconds": {Type: pluginsdk.TypeInt, Optional: true},
	}
}
