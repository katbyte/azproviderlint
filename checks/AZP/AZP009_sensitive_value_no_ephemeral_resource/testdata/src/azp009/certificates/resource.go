// Package certificates holds a typed resource in a package of its own.
package certificates

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type CertificateResource struct{}

func (CertificateResource) ResourceType() string { return "azurerm_certificate" }

func (CertificateResource) Arguments() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}
}

func (CertificateResource) Attributes() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"pfx": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
	}
}

type VaultCertificateResource struct{}

func (VaultCertificateResource) ResourceType() string { return "azurerm_vault_certificate" }

func (VaultCertificateResource) Attributes() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"pfx": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
	}
}
