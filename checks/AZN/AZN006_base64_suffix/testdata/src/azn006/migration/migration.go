package migration

import (
	"azn006/pluginsdk"
	"azn006/validation"
)

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"certificate": {Type: pluginsdk.TypeString, Required: true, ValidateFunc: validation.StringIsBase64},
	}
}
