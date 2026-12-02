package azs035

import (
	fwschema "azs035/framework/schema"
	"azs035/pluginsdk"
)

func resource() *pluginsdk.Resource {
	out := map[string]*pluginsdk.Schema{
		"admin_password": { // want `"admin_password" is named for a secret but is not sensitive - set Sensitive: true`
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"password": {
			Type:      pluginsdk.TypeString,
			Required:  true,
			Sensitive: true,
		},

		// one that is only read back is printed all the same
		"client_secret": { // want `"client_secret" is named for a secret but is not sensitive - set Sensitive: true`
			Type:     pluginsdk.TypeString,
			Computed: true,
		},

		"secret": { // want `"secret" is named for a secret but is not sensitive - set Sensitive: true`
			Type:      pluginsdk.TypeString,
			Optional:  true,
			Sensitive: false,
		},

		// the other names only a secret has: a connection string, a kind of key, and a token or URL that lets its holder in
		"connection_string": { // want `"connection_string" is named for a secret but is not sensitive - set Sensitive: true`
			Type:     pluginsdk.TypeString,
			Optional: true,
		},

		"primary_access_key":    {Type: pluginsdk.TypeString, Computed: true}, // want `"primary_access_key" is named for a secret but is not sensitive - set Sensitive: true`
		"secondary_key":         {Type: pluginsdk.TypeString, Computed: true}, // want `"secondary_key" is named for a secret but is not sensitive - set Sensitive: true`
		"storage_account_key":   {Type: pluginsdk.TypeString, Optional: true}, // want `"storage_account_key" is named for a secret but is not sensitive - set Sensitive: true`
		"sas_token":             {Type: pluginsdk.TypeString, Optional: true}, // want `"sas_token" is named for a secret but is not sensitive - set Sensitive: true`
		"oidc_request_token":    {Type: pluginsdk.TypeString, Optional: true}, // want `"oidc_request_token" is named for a secret but is not sensitive - set Sensitive: true`
		"backup_sas_url":        {Type: pluginsdk.TypeString, Optional: true}, // want `"backup_sas_url" is named for a secret but is not sensitive - set Sensitive: true`
		"api_key":               {Type: pluginsdk.TypeString, Optional: true, Sensitive: true},
		"sql_connection_string": {Type: pluginsdk.TypeString, Computed: true, Sensitive: true},

		// a key or token that is meant to be seen, or is not a secret at all
		"public_key":       {Type: pluginsdk.TypeString, Optional: true},
		"partition_key":    {Type: pluginsdk.TypeString, Optional: true},
		"key":              {Type: pluginsdk.TypeString, Optional: true},
		"validation_token": {Type: pluginsdk.TypeString, Computed: true},
		"token":            {Type: pluginsdk.TypeString, Optional: true},
		"sas_url_expiry":   {Type: pluginsdk.TypeString, Optional: true},

		// names that only mention one
		"secret_id":           {Type: pluginsdk.TypeString, Optional: true},
		"password_expiration": {Type: pluginsdk.TypeString, Optional: true},
		"secretary":           {Type: pluginsdk.TypeString, Optional: true},
		"passwordless":        {Type: pluginsdk.TypeString, Optional: true},

		// a flag and a block named for one hold none themselves
		"rotate_password": {Type: pluginsdk.TypeBool, Optional: true},

		"key_vault_secret": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {Type: pluginsdk.TypeString, Required: true},

					"old_password": {Type: pluginsdk.TypeString, Optional: true}, // want `"old_password" is named for a secret but is not sensitive - set Sensitive: true`
				},
			},
		},

		// never kept, so there is nothing of it to print
		"new_password": {
			Type:      pluginsdk.TypeString,
			Optional:  true,
			WriteOnly: true,
		},
	}

	out["proxy_password"] = &pluginsdk.Schema{ // want `"proxy_password" is named for a secret but is not sensitive - set Sensitive: true`
		Type:     pluginsdk.TypeString,
		Optional: true,
	}

	return &pluginsdk.Resource{Schema: out}
}

func attributes() map[string]fwschema.Attribute {
	return map[string]fwschema.Attribute{
		"shared_secret": fwschema.StringAttribute{Optional: true}, // want `"shared_secret" is named for a secret but is not sensitive - set Sensitive: true`

		"api_secret": fwschema.StringAttribute{Optional: true, Sensitive: true},

		"use_secret": fwschema.BoolAttribute{Optional: true},
	}
}

// a map that is not of properties
func other() map[string]struct{ Type string } {
	return map[string]struct{ Type string }{"password": {Type: "TypeString"}}
}
