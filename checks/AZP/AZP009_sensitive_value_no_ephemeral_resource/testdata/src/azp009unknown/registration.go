// Package azp009unknown registers an ephemeral resource whose name cannot be read, so any resource could be its, and none is reported.
package azp009unknown

import (
	"azp009unknown/secrets"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Registration struct{}

func (Registration) SupportedResources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"azurerm_vault": resourceVault(),
	}
}

func (Registration) EphemeralResources() []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		secrets.NewSecret,
	}
}

func resourceVault() *schema.Resource { // want resourceVault:"fills in secret"
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"secret": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}
