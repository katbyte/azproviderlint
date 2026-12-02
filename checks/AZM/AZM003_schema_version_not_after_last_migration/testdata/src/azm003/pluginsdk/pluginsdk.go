// Package pluginsdk mirrors terraform-provider-azurerm's internal/tf/pluginsdk.
package pluginsdk

import "azm003/schema"

type (
	Resource      = schema.Resource
	StateUpgrader = schema.StateUpgrader
)

type StateUpgrade interface{ UpgradeFunc() }

func StateUpgrades(map[int]StateUpgrade) []schema.StateUpgrader { return nil }
