package migration

import (
	"azm001/pluginsdk"
	"azm001/validation"
)

type CapybaraV0ToV1 struct{}

func (CapybaraV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:         pluginsdk.TypeString,
			Required:     true,
			ForceNew:     true,                        // want `a state migration's schema does not need ForceNew - remove it`
			ValidateFunc: validation.StringIsNotEmpty, // want `a state migration's schema does not need ValidateFunc - remove it`
		},

		"cuteness": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
			Default:  9000, // want `a state migration's schema does not need Default - remove it`
			ValidateFunc: validation.IntBetween( // want `a state migration's schema does not need ValidateFunc - remove it`
				1,
				9001,
			),
		},

		// what shape it was is all that is kept
		"pet_names": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Computed: true,
			MaxItems: 3, // want `a state migration's schema does not need MaxItems - remove it`
			Elem: &pluginsdk.Schema{
				Type:         pluginsdk.TypeString,
				ValidateFunc: validation.StringIsNotEmpty, // want `a state migration's schema does not need ValidateFunc - remove it`
			},
		},

		"burrow": {
			Type:       pluginsdk.TypeSet,
			Optional:   true,
			ConfigMode: pluginsdk.SchemaConfigModeAttr,
			Set:        hash,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"depth": {Type: pluginsdk.TypeInt, Optional: true, ConflictsWith: []string{"burrow.0.height"}}, // want `a state migration's schema does not need ConflictsWith - remove it`

					"height": {
						Type:        pluginsdk.TypeInt,
						Optional:    true,
						Description: "How high it is.", // want `a state migration's schema does not need Description - remove it`
					},
				},
			},
		},
	}
}

func hash(any) int { return 0 }
