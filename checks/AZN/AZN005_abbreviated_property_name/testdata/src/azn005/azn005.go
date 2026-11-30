package azn005

import (
	fwschema "azn005/framework/schema"
	"azn005/pluginsdk"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"rg_name": { // want `"rg_name" uses an abbreviation - name it "resource_group_name"`
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"resource_group_name": {Type: pluginsdk.TypeString, Required: true},

		"vm_size":      {Type: pluginsdk.TypeString, Optional: true}, // want `"vm_size" uses an abbreviation - name it "virtual_machine_size"`
		"source_vm_id": {Type: pluginsdk.TypeString, Optional: true}, // want `"source_vm_id" uses an abbreviation - name it "source_virtual_machine_id"`
		"vm":           {Type: pluginsdk.TypeString, Optional: true}, // want `"vm" uses an abbreviation - name it "virtual_machine"`
		"vm_rg":        {Type: pluginsdk.TypeString, Optional: true}, // want `"vm_rg" uses an abbreviation - name it "virtual_machine_resource_group"`

		// a word that only has the letters in it
		"vmware_enabled": {Type: pluginsdk.TypeBool, Optional: true},
		"org_name":       {Type: pluginsdk.TypeString, Optional: true},

		// wherever its schema comes from
		"target_vm": shared(), // want `"target_vm" uses an abbreviation - name it "target_virtual_machine"`
	}

	out["rg_id"] = &pluginsdk.Schema{Type: pluginsdk.TypeString, Optional: true} // want `"rg_id" uses an abbreviation - name it "resource_group_id"`

	return &pluginsdk.Resource{Schema: out}
}

func shared() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeString} }

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"vm_name": fwschema.StringAttribute{Optional: true}, // want `"vm_name" uses an abbreviation - name it "virtual_machine_name"`

		"virtual_machine_name": fwschema.StringAttribute{Optional: true},
	}
}
