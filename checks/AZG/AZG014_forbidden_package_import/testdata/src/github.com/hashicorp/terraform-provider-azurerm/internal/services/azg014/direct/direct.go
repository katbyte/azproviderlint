package direct

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients" // want `this package must not import internal/clients$`
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients/account"
)

var (
	_ clients.Client
	_ account.Account // a package under the banned one is fine
)

func Shared() {}
