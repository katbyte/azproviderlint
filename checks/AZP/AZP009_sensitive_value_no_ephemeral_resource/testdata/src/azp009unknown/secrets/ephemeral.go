// Package secrets holds an ephemeral resource whose name cannot be read.
package secrets

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
)

type Secret struct {
	name string
}

func NewSecret() ephemeral.EphemeralResource { return Secret{name: "azurerm_secret"} }

func (s Secret) Metadata(_ context.Context, _ ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = s.name
}
