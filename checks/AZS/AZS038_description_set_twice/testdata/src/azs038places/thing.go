// Package azs038places holds descriptions set both ways in each place, for the places setting given as functions and lists.
package azs038places

import (
	"github.com/hashicorp/terraform-plugin-framework/function"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func framework() fwschema.Schema {
	return fwschema.Schema{
		Description:         "Manages a Thing.",
		MarkdownDescription: "Manages a Thing.",
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{
				Description:         "The name of the Thing.",
				MarkdownDescription: "The name of the Thing.",
			},
		},
		Blocks: map[string]fwschema.Block{
			"rule": fwschema.ListNestedBlock{
				Description:         "The rules of the Thing.",
				MarkdownDescription: "The rules of the Thing.", // want `both Description and MarkdownDescription are set - keep one`
			},

			"zones": fwschema.SetNestedBlock{
				Description:         "The zones of the Thing.",
				MarkdownDescription: "The zones of the Thing.",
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
				MarkdownDescription: "The ID of the Thing.",
			},
		},
	}
}
