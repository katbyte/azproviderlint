// Package azs010markdowndescription holds descriptions set each way, for the setting that wants MarkdownDescription.
package azs010markdowndescription

import (
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// the plugin sdk has only Description, so it is all a property there can have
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
		MarkdownDescription: "Manages a Thing.",
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{ // want `property "name" is described with Description - use MarkdownDescription`
				Description: "The name of the Thing.",
			},

			"mode": fwschema.StringAttribute{
				Description:         "The mode of the Thing.",
				MarkdownDescription: "The `mode` of the Thing.",
			},
		},
	}
}
