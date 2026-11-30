package azn001

import (
	fwschema "azn001/framework/schema"
	"azn001/pluginsdk"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"timeout_seconds": { // want `"timeout_seconds" names its unit without _in_ - name it "timeout_in_seconds"`
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"timeout_in_seconds": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"disk_size_gb": { // want `"disk_size_gb" names its unit without _in_ - name it "disk_size_in_gb"`
			Type:     pluginsdk.TypeInt,
			Required: true,
		},

		"data_storage_size_in_gb": {Type: pluginsdk.TypeFloat, Optional: true},

		"soft_delete_retention_days": {Type: pluginsdk.TypeInt, Optional: true}, // want `"soft_delete_retention_days" names its unit without _in_ - name it "soft_delete_retention_in_days"`

		// time is counted in more than one
		"expiration_time_in_day": {Type: pluginsdk.TypeInt, Optional: true}, // want `"expiration_time_in_day" names a single unit of time - name it "expiration_time_in_days"`

		// a single hour or day is as likely a point on the clock or calendar
		"start_hour": {Type: pluginsdk.TypeInt, Optional: true},
		"week_day":   {Type: pluginsdk.TypeInt, Optional: true},

		// an amount per unit, and a count of units
		"requests_per_second": {Type: pluginsdk.TypeInt, Optional: true},
		"number_of_days":      {Type: pluginsdk.TypeInt, Optional: true},

		// text carries its own unit: "12h", "P1D"
		"retention_days":  {Type: pluginsdk.TypeString, Optional: true},
		"grace_period_mb": {Type: pluginsdk.TypeBool, Optional: true},

		// not a unit, and a unit with nothing before it
		"holidays": {Type: pluginsdk.TypeInt, Optional: true},
		"days":     {Type: pluginsdk.TypeInt, Optional: true},

		"backup": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"interval_minutes": {Type: pluginsdk.TypeInt, Required: true}, // want `"interval_minutes" names its unit without _in_ - name it "interval_in_minutes"`
				},
			},
		},

		// a schema that comes from a function cannot be read for its type
		"idle_timeout_minutes": timeout(),
	}

	out["memory_mb"] = &pluginsdk.Schema{ // want `"memory_mb" names its unit without _in_ - name it "memory_in_mb"`
		Type:     pluginsdk.TypeInt,
		Optional: true,
	}

	return &pluginsdk.Resource{Schema: out}
}

func timeout() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeInt} }

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"ttl_seconds": fwschema.Int64Attribute{Optional: true}, // want `"ttl_seconds" names its unit without _in_ - name it "ttl_in_seconds"`

		"ttl_in_seconds": fwschema.Int64Attribute{Optional: true},

		"window_hours": fwschema.StringAttribute{Optional: true},
	}
}

// a map that is not of properties
func other() map[string]int { return map[string]int{"timeout_seconds": 1} }
