// Package azs010places holds things with no description in each place, for the places setting given as functions and lists.
package azs010places

import (
	"github.com/hashicorp/terraform-plugin-framework/function"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resource() *schema.Resource {
	return &schema.Resource{
		Read: nil,
		Schema: map[string]*schema.Schema{
			"name": {
				Type: schema.TypeString,
			},

			"rules": { // want `property "rules" has no description`
				Type: schema.TypeList,
			},

			"zones": {
				Type: schema.TypeSet,
			},
		},
	}
}

func framework() fwschema.Schema {
	return fwschema.Schema{
		Attributes: map[string]fwschema.Attribute{
			"name": fwschema.StringAttribute{},
		},
		Blocks: map[string]fwschema.Block{
			"rule": fwschema.ListNestedBlock{}, // want `block "rule" has no description`
		},
	}
}

func definition() function.Definition {
	return function.Definition{ // want `function has no description`
		Summary: "thing",
		Parameters: []function.Parameter{
			function.StringParameter{Name: "id"},
		},
	}
}

type ThingResource struct{}

func (ThingResource) ResourceType() string { return "azurerm_thing" }
