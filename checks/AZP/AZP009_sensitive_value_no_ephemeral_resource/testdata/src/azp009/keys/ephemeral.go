// Package keys holds ephemeral resources, one named in full and one after the provider's name.
package keys

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
)

type AccountKeys struct{}

func NewAccountKeys() ephemeral.EphemeralResource { return AccountKeys{} }

func (AccountKeys) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = "azurerm_account_keys"
}

type Certificate struct{}

func NewCertificate() ephemeral.EphemeralResource { return Certificate{} }

func (Certificate) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_certificate"
}
