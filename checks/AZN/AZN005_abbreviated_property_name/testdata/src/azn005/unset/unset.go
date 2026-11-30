package unset

import "azn005/pluginsdk"

// nothing is an abbreviation until the settings say so
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"rg_name": {Type: pluginsdk.TypeString, Required: true},
		"vm_size": {Type: pluginsdk.TypeString, Optional: true},
	}
}
