package usestestonly

import "github.com/hashicorp/terraform-provider-azurerm/internal/services/azg014/testonly"

// only the tests of testonly import the banned package, which says nothing about its own code
var _ = testonly.Shared
