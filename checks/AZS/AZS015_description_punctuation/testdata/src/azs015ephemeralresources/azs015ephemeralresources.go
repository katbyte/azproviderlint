// Package azs015ephemeralresources holds descriptions with a line break in each place one can be, for the line-break setting given as "ephemeral-resources".
package azs015ephemeralresources

import (
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	ephemeralschema "github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/function"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resource() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Thing.\nIt has parts.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Description: "The name\nof the Thing.",
			},
		},
	}
}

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
		Description: "Gets a Thing's secret.\nIt has parts.", // want `description has a line break in it - use a space`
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
