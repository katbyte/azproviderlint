package direct // want package:`reaches \S+/internal/clients`

import _ "github.com/hashicorp/terraform-provider-azurerm/internal/clients" // want `this package must not import internal/clients$`
