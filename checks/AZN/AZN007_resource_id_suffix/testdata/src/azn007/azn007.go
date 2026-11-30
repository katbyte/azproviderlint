package azn007

import (
	"azn007/commonids"
	fwschema "azn007/framework/schema"
	"azn007/pluginsdk"
	"azn007/validate"
	"azn007/validation"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"subnet": { // want `"subnet" is checked as a resource ID - name it "subnet_id"`
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: commonids.ValidateSubnetID,
		},

		"subnet_id": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ValidateFunc: commonids.ValidateSubnetID,
		},

		// by a service's own check, and among other checks
		"virtual_network": {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validate.VirtualNetworkID},                                                        // want `"virtual_network" is checked as a resource ID - name it "virtual_network_id"`
		"scope":           {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validation.Any(validation.StringIsNotEmpty, commonids.ValidateResourceIDOrEmpty)}, // want `"scope" is checked as a resource ID - name it "scope_id"`

		// each value of a list
		"subnets": { // want `"subnets" holds values checked as resource IDs - name it "subnet_ids"`
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString, ValidateFunc: commonids.ValidateSubnetID},
		},

		"allowed_virtual_network": { // want `"allowed_virtual_network" holds values checked as resource IDs - name it "allowed_virtual_network_ids"`
			Type:     pluginsdk.TypeSet,
			Optional: true,
			Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString, ValidateFunc: validate.VirtualNetworkID},
		},

		"subnet_ids": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem:     &pluginsdk.Schema{Type: pluginsdk.TypeString, ValidateFunc: commonids.ValidateSubnetID},
		},

		// a block is named for what it is; the ID inside it is named on its own
		"network": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"subnet_id": {Type: pluginsdk.TypeString, Required: true, ValidateFunc: commonids.ValidateSubnetID},

					"gateway": {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: commonids.ValidateResourceIDOrEmpty}, // want `"gateway" is checked as a resource ID - name it "gateway_id"`
				},
			},
		},

		// checked as something else
		"tenant":               {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validation.IsUUID},
		"directory":            {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: commonids.ValidateTenantUUID},
		"virtual_network_name": {Type: pluginsdk.TypeString, Optional: true, ValidateFunc: validate.VirtualNetworkName},
		"name":                 {Type: pluginsdk.TypeString, Required: true},
	}

	out["source"] = &pluginsdk.Schema{Type: pluginsdk.TypeString, Optional: true, ValidateFunc: commonids.ValidateSubnetID} // want `"source" is checked as a resource ID - name it "source_id"`

	return &pluginsdk.Resource{Schema: out}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"peer_subnet": fwschema.StringAttribute{Optional: true, Validators: []any{commonids.ValidateSubnetID}}, // want `"peer_subnet" is checked as a resource ID - name it "peer_subnet_id"`

		"peer_subnet_id": fwschema.StringAttribute{Optional: true, Validators: []any{commonids.ValidateSubnetID}},

		// a check that does not say ID at the end of its name is not known to be one
		"hub_subnet": fwschema.StringAttribute{Optional: true, Validators: []any{commonids.SubnetIDValidator()}},
	}
}
