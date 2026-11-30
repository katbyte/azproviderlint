package azs037

import "azs037/pluginsdk"

func location() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeString,
		Required: true,
		ForceNew: true,
	}
}

func tags() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeMap,
		Optional: true,
	}
}

func enabled() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeBool,
		Optional: true,
	}
}

func sorted() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		// the parts of the ID and the location go first, in their own order
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"location": location(),

		"sku_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"tier": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		// each kind starts again
		"description": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"enabled": enabled(),

		// optional and computed is optional
		"zone": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			Computed: true,
		},

		// tags goes last of the optional ones
		"tags": tags(),

		"endpoint": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"fqdn": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}

func unsorted() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"tier": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"sku_name": { // want `"sku_name" is out of order - required properties are sorted A-Z, so it goes before "tier"`
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"description": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"zone": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		// one a function hands back is placed by its name too
		"enabled": enabled(), // want `"enabled" is out of order - optional properties are sorted A-Z, so it goes before "zone"`

		// only the first out of place after a late one is reported
		"mode": {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"fqdn": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"endpoint": { // want `"endpoint" is out of order - computed properties are sorted A-Z, so it goes before "fqdn"`
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		// a block's properties are sorted on their own
		"settings": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"depth": {
						Type:     pluginsdk.TypeInt,
						Optional: true,
					},

					"colour": { // want `"colour" is out of order - optional properties are sorted A-Z, so it goes before "depth"`
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
				},
			},
		},
	}
}

// what a resource belongs to sits with the name, and is reported until it is named as going first
func child() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"virtual_network_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"address_prefix": { // want `"address_prefix" is out of order - required properties are sorted A-Z, so it goes before "virtual_network_id"`
			Type:     pluginsdk.TypeString,
			Required: true,
		},
	}
}
