package downstream // want package:`reaches \S+/internal/clients`

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/azp009/direct"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/azp009/helpers"
)

// both are reported where they go wrong, so importing them is not reported again
var (
	_ = direct.Shared
	_ = helpers.Client
)
