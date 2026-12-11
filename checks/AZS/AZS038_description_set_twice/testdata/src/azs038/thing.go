// Package azs038 holds descriptions set each way, one field, both or neither.
package azs038

import (
	"github.com/hashicorp/terraform-plugin-framework/function"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resource() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Thing.",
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
		MarkdownDescription: "Manages a Thing.", // want `both Description and MarkdownDescription are set - keep one`
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{
				MarkdownDescription: "The name of the Thing.",
				Description:         "The name of the Thing.", // want `both Description and MarkdownDescription are set - keep one`
			},

			"mode": fwschema.StringAttribute{
				MarkdownDescription: "The mode of the Thing.",
			},

			"size": fwschema.StringAttribute{
				Description: "The size of the Thing.",
			},

			"zone": fwschema.StringAttribute{
				Optional: true,
			},
		},
		Blocks: map[string]fwschema.Block{
			"rule": fwschema.ListNestedBlock{
				Description:         "The rules of the Thing.",
				MarkdownDescription: "The `rules` of the Thing.", // want `both Description and MarkdownDescription are set - keep one`
			},
		},
	}
}

func definition() function.Definition {
	return function.Definition{
		Summary:             "thing",
		Description:         "Parses a Thing.",
		MarkdownDescription: "Parses a Thing.", // want `both Description and MarkdownDescription are set - keep one`
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:                "id",
				Description:         "The ID of the Thing.",
				MarkdownDescription: "The ID of the Thing.", // want `both Description and MarkdownDescription are set - keep one`
			},
		},
	}
}

func attribute(text string) fwschema.StringAttribute {
	return fwschema.StringAttribute{Description: text, MarkdownDescription: text} // want `both Description and MarkdownDescription are set - keep one`
}

func pointer() *fwschema.StringAttribute {
	return &fwschema.StringAttribute{
		Description:         "The name of the Thing.",
		MarkdownDescription: "The name of the Thing.", // want `both Description and MarkdownDescription are set - keep one`
	}
}
