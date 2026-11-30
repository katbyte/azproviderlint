package azm002

import (
	"azm002/commonschema"
	"azm002/features"
	"azm002/pluginsdk"
)

// a resource's own schema is built however it likes
func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"location": commonschema.Location(),
	}

	if !features.FivePointOh() {
		out["tags"] = commonschema.Tags()
	}

	return &pluginsdk.Resource{Schema: out}
}
