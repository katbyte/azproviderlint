package azn004

import (
	fwschema "azn004/framework/schema"
	"azn004/pluginsdk"
)

func spread() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"sku_name": { // want `"sku_name" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "name" in it`
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"sku_family": {Type: pluginsdk.TypeString, Optional: true}, // want `"sku_family" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "family" in it`

		// wherever its schema comes from
		"sku_tier": tier(), // want `"sku_tier" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "tier" in it`
	}

	out["sku_capacity"] = &pluginsdk.Schema{Type: pluginsdk.TypeInt, Optional: true} // want `"sku_capacity" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "capacity" in it`

	return &pluginsdk.Resource{Schema: out}
}

func tier() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeString} }

// the two ways it is done: one property, or one block
func single() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"sku": {Type: pluginsdk.TypeString, Optional: true},
	}
}

func block() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"sku": {
			Type:     pluginsdk.TypeList,
			Required: true,
			MaxItems: 1,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name":     {Type: pluginsdk.TypeString, Required: true},
					"capacity": {Type: pluginsdk.TypeInt, Optional: true},
				},
			},
		},

		// names that only have the letters in them
		"skull_count":  {Type: pluginsdk.TypeInt, Optional: true},
		"premium_sku":  {Type: pluginsdk.TypeString, Optional: true},
		"allowed_skus": {Type: pluginsdk.TypeString, Optional: true},
	}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"sku_size": fwschema.StringAttribute{Optional: true}, // want `"sku_size" keeps part of the SKU in a property of its own - use one sku property, or a sku block with "size" in it`

		"sku": fwschema.StringAttribute{Optional: true},
	}
}
