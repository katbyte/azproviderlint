package azs033

import (
	"azs033/pluginsdk"
	"azs033/validation"
)

const limit = 20

func resource() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		Schema: map[string]*pluginsdk.Schema{
			"webhook_uris": { // want `list "webhook_uris" has no MaxItems - set how many the API accepts`
				Type:     pluginsdk.TypeList,
				Required: true,
				MinItems: 1,
				Elem: &pluginsdk.Schema{
					Type:         pluginsdk.TypeString,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},

			"allowed_ports": { // want `set "allowed_ports" has no MaxItems - set how many the API accepts`
				Type:     pluginsdk.TypeSet,
				Optional: true,
				Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeInt},
			},

			"email_addresses": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				MaxItems: limit,
				Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
			},

			// a limit of none is no limit
			"scopes": { // want `list "scopes" has no MaxItems - set how many the API accepts`
				Type:     pluginsdk.TypeList,
				Optional: true,
				MaxItems: 0,
				Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
			},

			// only read back, so nobody sets it
			"outbound_ip_addresses": {
				Type:     pluginsdk.TypeList,
				Computed: true,
				Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
			},

			// blocks, and a map, are not lists of plain values
			"rule": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Elem: &pluginsdk.Resource{
					Schema: map[string]*pluginsdk.Schema{
						"name": {Type: pluginsdk.TypeString, Required: true},

						"addresses": { // want `set "addresses" has no MaxItems - set how many the API accepts`
							Type:     pluginsdk.TypeSet,
							Required: true,
							Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
						},
					},
				},
			},

			"tags": {
				Type:     pluginsdk.TypeMap,
				Optional: true,
				Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
			},

			// what it holds comes from a function, so it cannot be read
			"zones": {
				Type:     pluginsdk.TypeList,
				Optional: true,
				Elem:     zone(),
			},
		},
	}
}

func zone() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeString} }

// a property with no name of its own in sight
func shared() *pluginsdk.Schema {
	return &pluginsdk.Schema{ // want `list has no MaxItems - set how many the API accepts`
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString},
	}
}
