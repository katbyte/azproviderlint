// Package migration holds what old state looked like, which nobody sets.
package migration

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func prior() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"password": {
			Type:      schema.TypeString,
			Optional:  true,
			Sensitive: true,
		},
	}
}
