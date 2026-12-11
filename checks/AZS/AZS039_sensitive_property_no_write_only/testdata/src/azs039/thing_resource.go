package azs039

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// the provider reaches the plugin sdk through aliases like this one
type Schema = schema.Schema

func resourceThing() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
			},

			"password": { // want `sensitive property "password" is kept in state - add a write-only "password_wo" beside it`
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},

			"api_key": { // want `sensitive property "api_key" is kept in state - add a write-only "api_key_wo" beside it`
				Type:      schema.TypeString,
				Required:  true,
				Sensitive: true,
			},

			"token": { // want `sensitive property "token" is kept in state - add a write-only "token_wo" beside it`
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				Sensitive: true,
			},

			"admin_password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},

			"admin_password_wo": {
				Type:      schema.TypeString,
				Optional:  true,
				WriteOnly: true,
			},

			"admin_password_wo_version": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"primary_key": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},

			"old_password": {
				Type:       schema.TypeString,
				Optional:   true,
				Sensitive:  true,
				Deprecated: "`old_password` will be removed in favour of `admin_password` in version 5.0 of the provider.",
			},

			"secret_wo": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
			},

			"credentials": {
				Type:      schema.TypeList,
				Optional:  true,
				Sensitive: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"client_secret": { // want `sensitive property "client_secret" is kept in state - add a write-only "client_secret_wo" beside it`
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
					},
				},
			},
		},
	}
}

func provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"client_secret": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
		},
	}
}
