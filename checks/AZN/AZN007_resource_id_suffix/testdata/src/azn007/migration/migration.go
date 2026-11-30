package migration

import (
	"azn007/commonids"
	"azn007/pluginsdk"
)

// old state is whatever it was
func schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"subnet": {Type: pluginsdk.TypeString, Required: true, ValidateFunc: commonids.ValidateSubnetID},
	}
}
