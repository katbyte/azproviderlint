package azs039

import (
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func frameworkResource() fwschema.Schema {
	return fwschema.Schema{
		Attributes: map[string]fwschema.Attribute{
			"password": fwschema.StringAttribute{ // want `sensitive property "password" is kept in state - add a write-only "password_wo" beside it`
				Optional:  true,
				Sensitive: true,
			},

			"admin_password": fwschema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},

			"admin_password_wo": fwschema.StringAttribute{
				Optional:  true,
				WriteOnly: true,
			},

			"old_password": fwschema.StringAttribute{
				Optional:           true,
				Sensitive:          true,
				DeprecationMessage: "`old_password` will be removed in version 5.0 of the provider.",
			},
		},
	}
}

func frameworkDataSource() dsschema.Schema {
	return dsschema.Schema{
		Attributes: map[string]dsschema.Attribute{
			"key": dsschema.StringAttribute{
				Required:  true,
				Sensitive: true,
			},
		},
	}
}
