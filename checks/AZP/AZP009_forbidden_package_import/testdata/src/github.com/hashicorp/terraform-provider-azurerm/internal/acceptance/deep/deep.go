package deep // want package:`reaches \S+/internal/clients`

import "github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"

var Client = testclient.Build
