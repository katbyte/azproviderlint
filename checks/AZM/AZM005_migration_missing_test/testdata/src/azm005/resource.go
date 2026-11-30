package azm005

import "azm005/migration"

type CapybaraResource struct{}

func (CapybaraResource) Upgraders() map[int]any {
	return map[int]any{
		0: migration.CapybaraV0ToV1{},
		1: migration.CapybaraV1ToV2{},
		2: &migration.CapybaraV2ToV3{},
	}
}

// a numbered literal of any other type is not a migration
func (CapybaraResource) Names() map[int]any {
	return map[int]any{0: CapybaraResource{}}
}
