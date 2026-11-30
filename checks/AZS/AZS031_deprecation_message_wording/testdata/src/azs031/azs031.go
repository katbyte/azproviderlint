package azs031

import (
	fwschema "azs031/framework/schema"
	"azs031/pluginsdk"
)

const removed = " and will be removed in v6.0 of the AzureRM Provider"

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"enable_scaling": {
			Type:       pluginsdk.TypeBool,
			Optional:   true,
			Deprecated: "`enable_scaling` has been deprecated in favour of `scaling_enabled` and will be removed in v6.0 of the AzureRM Provider",
		},

		// with nothing in its place, and with a reason after
		"legacy_mode": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`legacy_mode` has been deprecated" + removed + ". The API no longer reads it.",
		},

		"compression": {
			Type:       pluginsdk.TypeBool,
			Optional:   true,
			Deprecated: "This property has been renamed to `compression_enabled` and will be removed in v6.0 of the provider",
		},

		"endpoint": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`endpoint` has been deprecated in favour of `primary_endpoint` and `secondary_endpoint` and will be removed in v6.0 of the AzureRM provider",
		},

		"sku_name": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "this property is deprecated, use `sku` instead", // want "deprecation message is not worded as agreed - write \"`old` has been deprecated in favour of `new` and will be removed in vX.0 of the AzureRM Provider\""
		},

		// no version it goes in
		"tier": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`tier` has been deprecated in favour of `sku`", // want "deprecation message is not worded as agreed"
		},

		// a minor version is not when a property goes
		"zone": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`zone` has been deprecated in favour of `zones` and will be removed in v5.1 of the AzureRM Provider", // want "deprecation message is not worded as agreed"
		},

		// copied from another property
		"enable_backup": {
			Type:       pluginsdk.TypeBool,
			Optional:   true,
			Deprecated: "`enable_scaling` has been deprecated in favour of `backup_enabled` and will be removed in v6.0 of the AzureRM Provider", // want "deprecation message names `enable_scaling` but the property is `enable_backup`"
		},

		"rule": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					// named by its full path
					"enable_logs": {
						Type:       pluginsdk.TypeBool,
						Optional:   true,
						Deprecated: "`rule.0.enable_logs` has been deprecated in favour of `rule.0.logs_enabled` and will be removed in v6.0 of the AzureRM Provider",
					},
				},
			},
		},
	}

	out["enable_https"] = &pluginsdk.Schema{
		Type:       pluginsdk.TypeBool,
		Optional:   true,
		Deprecated: "`enable_http` has been deprecated in favour of `https_enabled` and will be removed in v6.0 of the AzureRM Provider", // want "deprecation message names `enable_http` but the property is `enable_https`"
	}

	return &pluginsdk.Resource{Schema: out}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"edge_zone": fwschema.StringAttribute{
			Optional:           true,
			DeprecationMessage: "use `zone`", // want "deprecation message is not worded as agreed"
		},

		"zone": fwschema.StringAttribute{Optional: true},
	}
}

// a message that is put together when the provider runs cannot be read
func built(version string) *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:       pluginsdk.TypeString,
		Optional:   true,
		Deprecated: "going in " + version,
	}
}
