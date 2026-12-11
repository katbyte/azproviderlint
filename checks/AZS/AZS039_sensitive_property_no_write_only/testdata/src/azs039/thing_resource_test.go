package azs039

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func testSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"password": {
			Type:      schema.TypeString,
			Optional:  true,
			Sensitive: true,
		},
	}
}
