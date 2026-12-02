package azm003

import (
	"azm003/migration"
	"azm003/pluginsdk"
	"azm003/sdk"
)

const two = 2

func right() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		SchemaVersion: 2,
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.CapybaraV0ToV1{},
			1: migration.CapybaraV1ToV2{},
		}),
	}
}

func behind() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		SchemaVersion: 1, // want `SchemaVersion is 1 but the last state migration starts from version 1 - make it 2`
		StateUpgraders: pluginsdk.StateUpgrades(map[int]pluginsdk.StateUpgrade{
			0: migration.CapybaraV0ToV1{},
			1: migration.CapybaraV1ToV2{},
		}),
	}
}

func ahead() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: two + 1, // want `SchemaVersion is 3 but the last state migration starts from version 0 - make it 1`
		Upgraders: map[int]pluginsdk.StateUpgrade{
			0: migration.CapybaraV0ToV1{},
		},
	}
}

func gap() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: 3,
		Upgraders: map[int]pluginsdk.StateUpgrade{ // want `there is no state migration from version 1, so state at that version is never upgraded`
			0: migration.CapybaraV0ToV1{},
			2: &migration.CapybaraV2ToV3{},
		},
	}
}

func misfiled() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: two,
		Upgraders: map[int]pluginsdk.StateUpgrade{
			0: migration.CapybaraV1ToV2{}, // want `CapybaraV1ToV2 is registered as the state migration from version 0 - register it under 1`
			1: migration.Legacy{},
		},
	}
}

func misfiledSmallTo() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: two,
		Upgraders: map[int]pluginsdk.StateUpgrade{
			0: migration.OtterV1toV2{}, // want `OtterV1toV2 is registered as the state migration from version 0 - register it under 1`
			1: migration.Legacy{},
		},
	}
}

// migrations before the first one kept may have been dropped
func dropped() sdk.StateUpgradeData {
	return sdk.StateUpgradeData{
		SchemaVersion: 3,
		Upgraders: map[int]pluginsdk.StateUpgrade{
			1: migration.CapybaraV1ToV2{},
			2: migration.CapybaraV2ToV3{},
		},
	}
}

func none() *pluginsdk.Resource {
	return &pluginsdk.Resource{
		SchemaVersion: 1, // want `SchemaVersion is 1 but the resource has no state migrations - add one from each version before it`
	}
}

func unversioned() []*pluginsdk.Resource {
	return []*pluginsdk.Resource{
		{},
		{SchemaVersion: 0},

		// the plugin SDK's older way of migrating is not read
		{SchemaVersion: 1, MigrateState: func() {}},

		// nor are migrations that are not written out
		{SchemaVersion: 4, StateUpgraders: upgraders()},
	}
}

func upgraders() []pluginsdk.StateUpgrader { return nil }
