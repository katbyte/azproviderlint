package azn002

import (
	fwschema "azn002/framework/schema"
	"azn002/pluginsdk"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"sampling_percent": { // want `"sampling_percent" is a percentage - name it "sampling_percentage"`
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"sampling_percentage": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"threshold_in_percent":      {Type: pluginsdk.TypeFloat, Optional: true}, // want `"threshold_in_percent" is a percentage - name it "threshold_percentage"`
		"scale_down_in_percentage":  {Type: pluginsdk.TypeInt, Optional: true},   // want `"scale_down_in_percentage" is a percentage - name it "scale_down_percentage"`
		"max_surge_pct":             {Type: pluginsdk.TypeInt, Optional: true},   // want `"max_surge_pct" is a percentage - name it "max_surge_percentage"`
		"percentage_complete":       {Type: pluginsdk.TypeInt, Computed: true},   // want `"percentage_complete" is a percentage - name it to end in _percentage`
		"cpu_percent_threshold":     {Type: pluginsdk.TypeInt, Optional: true},   // want `"cpu_percent_threshold" is a percentage - name it to end in _percentage`
		"percentage":                {Type: pluginsdk.TypeInt, Optional: true},
		"memory_usage_percentage":   {Type: pluginsdk.TypeFloat, Computed: true},
		"percentile":                {Type: pluginsdk.TypeInt, Optional: true},
		"percent_encoding_enabled":  {Type: pluginsdk.TypeBool, Optional: true},
		"rollout_percent_schedule":  {Type: pluginsdk.TypeString, Optional: true},
		"traffic_percent_from_func": percent(),
	}

	out["weight_percent"] = &pluginsdk.Schema{ // want `"weight_percent" is a percentage - name it "weight_percentage"`
		Type:     pluginsdk.TypeInt,
		Optional: true,
	}

	return &pluginsdk.Resource{Schema: out}
}

// a schema that comes from a function cannot be read for its type
func percent() *pluginsdk.Schema { return &pluginsdk.Schema{Type: pluginsdk.TypeInt} }

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"canary_percent": fwschema.Int64Attribute{Optional: true}, // want `"canary_percent" is a percentage - name it "canary_percentage"`

		"canary_percentage": fwschema.Float64Attribute{Optional: true},
	}
}
