// Package azs010both holds descriptions set each way, for the setting that wants both fields.
package azs010both

import (
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resource() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Thing.",
		Read:        nil,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "The name of the Thing.",
			},
		},
	}
}

func framework() fwschema.Schema {
	return fwschema.Schema{
		Description:         "Manages a Thing.",
		MarkdownDescription: "Manages a Thing.",
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{ // want `property "name" has no MarkdownDescription`
				Description: "The name of the Thing.",
			},

			"mode": fwschema.StringAttribute{ // want `property "mode" has no Description`
				MarkdownDescription: "The `mode` of the Thing.",
			},

			"zone": fwschema.StringAttribute{ // want `property "zone" has no description`
				Optional: true,
			},
		},
	}
}
