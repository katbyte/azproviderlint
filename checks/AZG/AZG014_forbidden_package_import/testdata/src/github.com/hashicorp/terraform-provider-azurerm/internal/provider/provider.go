package provider // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/clients"

// the provider itself is not one of the checked folders
var _ clients.Client
