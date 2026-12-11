package azp009

import (
	"azp009/certificates"
	"azp009/keys"

	"github.com/example/provider/sdk"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Registration struct{}

func (Registration) SupportedResources() map[string]*schema.Resource {
	resources := map[string]*schema.Resource{
		"azurerm_account": resourceAccount(),
		"azurerm_vault":   resourceVault(), // want `"azurerm_vault" keeps sensitive values Azure fills in, such as "secret", in state - add an ephemeral resource named for it to read them`
		"azurerm_plain":   resourcePlain(),
		"azurerm_login":   resourceLogin(),
		"azurerm_token":   resourceToken(), // want `"azurerm_token" keeps sensitive values Azure fills in, such as "token", in state - add an ephemeral resource named for it to read them`
		"azurerm_old":     resourceOld(),
		"azurerm_nested":  resourceNested(), // want `"azurerm_nested" keeps sensitive values Azure fills in, such as "password", in state - add an ephemeral resource named for it to read them`
	}

	if featureFlag() {
		resources["azurerm_flagged"] = resourceVault() // want `"azurerm_flagged" keeps sensitive values Azure fills in, such as "secret", in state - add an ephemeral resource named for it to read them`
	}

	return resources
}

func (Registration) SupportedDataSources() map[string]*schema.Resource {
	return map[string]*schema.Resource{
		"azurerm_vault": dataSourceVault(), // want `"azurerm_vault" keeps sensitive values Azure fills in, such as "secret", in state - add an ephemeral resource named for it to read them`
	}
}

func (Registration) Resources() []sdk.Resource {
	resources := []sdk.Resource{
		certificates.CertificateResource{},
		certificates.VaultCertificateResource{}, // want `"azurerm_vault_certificate" keeps sensitive values Azure fills in, such as "pfx", in state - add an ephemeral resource named for it to read them`
	}

	if featureFlag() {
		resources = append(resources, SecretResource{}) // want `"azurerm_secret" keeps sensitive values Azure fills in, such as "value", in state - add an ephemeral resource named for it to read them`
	}

	return resources
}

func (Registration) DataSources() []sdk.DataSource {
	return []sdk.DataSource{}
}

func (Registration) EphemeralResources() []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		keys.NewAccountKeys,
		keys.NewCertificate,
	}
}

func featureFlag() bool { return true }
