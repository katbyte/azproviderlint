package far // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/deep" // want `this package must not reach internal/clients, and this import does: internal/acceptance/deep -> internal/acceptance/testclient -> internal/clients$`

var _ = deep.Client
