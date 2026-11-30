package azs032

import (
	"azs032/features"
	"azs032/pluginsdk"
)

// as the guide has it: the schema as it will be, then both names patched until the old one goes
func right() map[string]*pluginsdk.Schema {
	args := map[string]*pluginsdk.Schema{
		"scaling_enabled": {
			Type:     pluginsdk.TypeBool,
			Optional: true,
			Default:  false,
		},
	}

	if !features.FivePointOh() {
		args["enable_scaling"] = &pluginsdk.Schema{
			Type:          pluginsdk.TypeBool,
			Optional:      true,
			Computed:      true,
			ConflictsWith: []string{"scaling_enabled"},
			Deprecated:    "`enable_scaling` has been deprecated in favour of `scaling_enabled` and will be removed in v5.0 of the AzureRM Provider",
		}

		args["scaling_enabled"] = &pluginsdk.Schema{
			Type:          pluginsdk.TypeBool,
			Optional:      true,
			Computed:      true,
			ConflictsWith: []string{"enable_scaling"},
		}
	}

	return args
}

func neither() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"enable_backup": { // want "deprecated `enable_backup` is replaced by `backup_enabled`, so until it is removed it must be Computed and set ConflictsWith to `backup_enabled`"
			Type:       pluginsdk.TypeBool,
			Optional:   true,
			Deprecated: "`enable_backup` has been deprecated in favour of `backup_enabled` and will be removed in v5.0 of the AzureRM Provider",
		},

		"backup_enabled": { // want "`backup_enabled` replaces `enable_backup`, so until that is removed it must be Computed and set ConflictsWith to `enable_backup`"
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},
	}
}

func half() map[string]*pluginsdk.Schema {
	args := map[string]*pluginsdk.Schema{
		"compression": { // want "deprecated `compression` is replaced by `compression_enabled`, so until it is removed it must be Computed$"
			Type:          pluginsdk.TypeBool,
			Optional:      true,
			ConflictsWith: []string{"compression_enabled"},
			Deprecated:    "This property has been renamed to `compression_enabled` and will be removed in v5.0 of the provider",
		},

		"compression_enabled": { // want "`compression_enabled` replaces `compression`, so until that is removed it must set ConflictsWith to `compression`"
			Type:     pluginsdk.TypeBool,
			Optional: true,
		},
	}

	// a field set after the schema counts
	args["compression_enabled"].Computed = true

	return args
}

// one of the two must be set, which keeps them apart as well, and a path names its last property
func nested() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: map[string]*pluginsdk.Schema{
				"enable_logs": {
					Type:         pluginsdk.TypeBool,
					Optional:     true,
					Computed:     true,
					ExactlyOneOf: []string{"rule.0.enable_logs", "rule.0.logs_enabled"},
					Deprecated:   "`rule.0.enable_logs` has been deprecated in favour of `rule.0.logs_enabled` and will be removed in v5.0 of the AzureRM Provider",
				},

				"logs_enabled": {
					Type:         pluginsdk.TypeBool,
					Optional:     true,
					Computed:     true,
					ExactlyOneOf: []string{"rule.0.enable_logs", "rule.0.logs_enabled"},
				},
			},
		},
	}
}

var both = []string{"endpoint", "primary_endpoint"}

func unread() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		// replaced by two properties, which is a split and not a rename
		"endpoints": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`endpoints` has been deprecated in favour of `primary_endpoint` and `secondary_endpoint` and will be removed in v5.0 of the AzureRM Provider",
		},

		// deprecated with nothing in its place
		"legacy_mode": {
			Type:       pluginsdk.TypeString,
			Optional:   true,
			Deprecated: "`legacy_mode` has been deprecated and will be removed in v5.0 of the AzureRM Provider",
		},

		// conflicts that are not written out are taken as right, and a new name whose schema is elsewhere is not looked for
		"endpoint": {
			Type:          pluginsdk.TypeString,
			Optional:      true,
			Computed:      true,
			ConflictsWith: both,
			Deprecated:    "`endpoint` has been deprecated in favour of `main_endpoint` and will be removed in v5.0 of the AzureRM Provider",
		},
	}
}
