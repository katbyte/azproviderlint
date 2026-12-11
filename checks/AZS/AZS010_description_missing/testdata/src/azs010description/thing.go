// Package azs010description holds descriptions set each way, for the setting that wants Description.
package azs010description

import (
	"github.com/hashicorp/terraform-plugin-framework/function"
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
	return fwschema.Schema{ // want `schema is described with MarkdownDescription - use Description`
		MarkdownDescription: "Manages a Thing.",
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{ // want `property "name" is described with MarkdownDescription - use Description`
				MarkdownDescription: "The name of the Thing.",
			},

			"mode": fwschema.StringAttribute{
				Description:         "The mode of the Thing.",
				MarkdownDescription: "The `mode` of the Thing.",
			},

			"size": fwschema.StringAttribute{
				Description: "The size of the Thing.",
			},

			"zone": fwschema.StringAttribute{ // want `property "zone" has no description`
				Optional: true,
			},
		},
	}
}

func definition() function.Definition {
	return function.Definition{
		Summary:     "thing",
		Description: "Parses a Thing.",
		Parameters: []function.Parameter{
			function.StringParameter{Name: "id", MarkdownDescription: "The ID of the Thing."}, // want `parameter is described with MarkdownDescription - use Description`
		},
	}
}
