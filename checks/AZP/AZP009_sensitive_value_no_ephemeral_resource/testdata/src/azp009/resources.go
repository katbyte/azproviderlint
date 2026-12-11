package azp009

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAccount() *schema.Resource { // want resourceAccount:"fills in primary_key"
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"primary_key": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
		},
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

func resourcePlain() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

// a value the user sets is left to AZS039
func resourceLogin() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
		},
	}
}

func resourceToken() *schema.Resource { // want resourceToken:"fills in token"
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"token": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				Sensitive: true,
			},
		},
	}
}

func resourceOld() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"old_key": {
				Type:       schema.TypeString,
				Computed:   true,
				Sensitive:  true,
				Deprecated: "`old_key` will be removed in version 5.0 of the provider.",
			},
		},
	}
}

func resourceNested() *schema.Resource { // want resourceNested:"fills in password"
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"credentials": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"password": {
							Type:      schema.TypeString,
							Computed:  true,
							Sensitive: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceVault() *schema.Resource { // want dataSourceVault:"fills in secret"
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

type SecretResource struct{} // want SecretResource:"fills in value"

func (SecretResource) ResourceType() string { return "azurerm_secret" }

func (SecretResource) Attributes() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"value": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
	}
}
