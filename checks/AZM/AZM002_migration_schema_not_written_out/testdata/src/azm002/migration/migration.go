package migration

import (
	"azm002/commonschema"
	"azm002/features"
	"azm002/pluginsdk"
)

type CapybaraV0ToV1 struct{}

func (CapybaraV0ToV1) Schema() map[string]*pluginsdk.Schema {
	out := map[string]*pluginsdk.Schema{
		// written out, as it was
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"location": commonschema.Location(), // want `a state migration's schema must be written out - copy what commonschema\.Location\(\) gave when the migration was written`

		"identity": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem:     commonschema.Identity(), // want `a state migration's schema must be written out - copy what commonschema\.Identity\(\) gave when the migration was written`
		},

		// a function in the migration's own package is as fixed as the migration is
		"burrow": burrowV0(),

		// a call that gives something other than a schema is not one
		commonschema.Name(): {
			Type:     pluginsdk.TypeString,
			Optional: true,
		},
	}

	if !features.FivePointOh() { // want `a state migration's schema must not turn on features\.FivePointOh\(\) - write out what the schema was`
		out["tags"] = commonschema.Tags() // want `a state migration's schema must be written out - copy what commonschema\.Tags\(\) gave when the migration was written`
	}

	return out
}

func burrowV0() *pluginsdk.Schema {
	return &pluginsdk.Schema{
		Type:     pluginsdk.TypeList,
		Optional: true,
		Elem: &pluginsdk.Resource{
			Schema: commonschema.Capybara(), // want `a state migration's schema must be written out - copy what commonschema\.Capybara\(\) gave when the migration was written`
		},
	}
}

// what the migration does to the state is not its schema
func (CapybaraV0ToV1) UpgradeFunc() func(map[string]any) map[string]any {
	return func(state map[string]any) map[string]any {
		if features.FivePointOh() {
			state["name"] = commonschema.Name()
		}

		return state
	}
}
