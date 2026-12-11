package azs038

import (
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func testAttribute() fwschema.StringAttribute {
	return fwschema.StringAttribute{
		Description:         "The name of the Thing.",
		MarkdownDescription: "The name of the Thing.",
	}
}
