// Package azs015resources holds descriptions with a line break in each place one can be, for the line-break setting given as "resources".
package azs015resources

import (
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	ephemeralschema "github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/function"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resource() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Thing.\nIt has parts.", // want `description has a line break in it - use a space`
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "The name\nof the Thing.",
			},

			"rule": {
				Type:        schema.TypeList,
				Description: "The rules\nof the Thing.",
			},

			"zones": {
				Type:        schema.TypeSet,
				Description: "The zones\nof the Thing.",
			},
		},
	}
}

func framework() fwschema.Schema {
	return fwschema.Schema{
		Description: "Manages a Thing.\nIt has parts.", // want `description has a line break in it - use a space`
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{
				Description: "The name\nof the Thing.",
			},
		},
		Blocks: map[string]fwschema.Block{
			"rule": fwschema.ListNestedBlock{
				Description: "The rules\nof the Thing.",
			},

			"zones": fwschema.SetNestedBlock{
				Description: "The zones\nof the Thing.",
			},
		},
	}
}

type ThingResource struct{}

func (ThingResource) ResourceType() string { return "azurerm_thing" }

func (ThingResource) Description() string {
	return "Manages a Thing.\nIt has parts." // want `description has a line break in it - use a space`
}

// a function, an action, an ephemeral resource and a list resource each have a place of their own
func definition() function.Definition {
	return function.Definition{
		Summary:     "thing",
		Description: "Parses a Thing.\n\nIt has parts.",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:        "id",
				Description: "The ID\nof the Thing.",
			},
		},
	}
}

func action() actionschema.Schema {
	return actionschema.Schema{
		Description: "Restarts a Thing.\nIt has parts.",
		Attributes: map[string]actionschema.Attribute{
			"name": actionschema.StringAttribute{
				Description: "The name\nof the Thing.",
			},
		},
	}
}

func ephemeral() ephemeralschema.Schema {
	return ephemeralschema.Schema{
		Description: "Gets a Thing's secret.\nIt has parts.",
		Attributes: map[string]ephemeralschema.Attribute{
			"name": ephemeralschema.StringAttribute{
				Description: "The name\nof the Thing.",
			},
		},
	}
}

func list() listschema.Schema {
	return listschema.Schema{
		Description: "Lists Things.\nIt has parts.",
		Attributes: map[string]listschema.Attribute{
			"name": listschema.StringAttribute{
				Description: "The name\nof the Thing.",
			},
		},
	}
}
