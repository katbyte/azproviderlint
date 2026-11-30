package azg014 // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/clients" // want `this package must not import internal/clients$`

var _ clients.Client
