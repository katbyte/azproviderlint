package testclient // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/clients"

// outside the checked folders, so not reported, but known to get there
func Build() *clients.Client { return &clients.Client{} }
