// Package sdk mirrors terraform-provider-azurerm's internal/sdk.
package sdk

import "azm003/pluginsdk"

type StateUpgradeData struct {
	SchemaVersion int
	Upgraders     map[int]pluginsdk.StateUpgrade
}
