package testhelpers // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient" // want `this package must not reach internal/clients, and this import does: internal/acceptance/testclient -> internal/clients$`

// no name is special: a package is allowed when the settings name it
var _ = testclient.Build
