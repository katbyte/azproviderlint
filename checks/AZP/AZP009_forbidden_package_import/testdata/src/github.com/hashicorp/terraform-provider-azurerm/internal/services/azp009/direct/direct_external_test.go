package direct_test

import (
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance/testclient"
	"github.com/hashicorp/terraform-provider-azurerm/internal/clients"
)

// and so may a test in the _test package
var (
	_ clients.Client
	_ = testclient.Build
)
