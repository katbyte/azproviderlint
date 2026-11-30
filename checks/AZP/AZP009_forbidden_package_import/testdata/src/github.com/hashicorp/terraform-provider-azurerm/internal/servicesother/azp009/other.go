package azp009 // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/clients"

// a folder whose name only starts the same is not checked
var _ clients.Client
