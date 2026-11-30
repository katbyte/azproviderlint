package azn003

import (
	fwschema "azn003/framework/schema"
	"azn003/pluginsdk"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"firewall_properties": { // want `"firewall_properties" ends in a word that adds nothing - name it "firewall"`
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {Type: pluginsdk.TypeString, Required: true},

					"rule_properties": {Type: pluginsdk.TypeString, Optional: true}, // want `"rule_properties" ends in a word that adds nothing - name it "rule"`
				},
			},
		},

		"firewall": {Type: pluginsdk.TypeString, Optional: true},

		// the word on its own, or elsewhere in the name, is not an ending
		"properties":            {Type: pluginsdk.TypeString, Optional: true},
		"properties_json":       {Type: pluginsdk.TypeString, Optional: true},
		"custom_properties_map": {Type: pluginsdk.TypeString, Optional: true},

		// other words are not reported until they are set
		"network_settings": {Type: pluginsdk.TypeString, Optional: true},

		// wherever its schema comes from
		"storage_properties": shared(), // want `"storage_properties" ends in a word that adds nothing - name it "storage"`
	}

	out["backup_properties"] = &pluginsdk.Schema{Type: pluginsdk.TypeString, Optional: true} // want `"backup_properties" ends in a word that adds nothing - name it "backup"`

	return &pluginsdk.Resource{Schema: out}
}

func shared() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeString} }

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"extended_properties": fwschema.StringAttribute{Optional: true}, // want `"extended_properties" ends in a word that adds nothing - name it "extended"`

		"extended": fwschema.StringAttribute{Optional: true},
	}
}

// a map that is not of properties
func other() map[string]string { return map[string]string{"firewall_properties": ""} }
