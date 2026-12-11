// Package migration holds what old state looked like, which no docs are made from.
package migration

import (
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func prior() fwschema.Schema {
	return fwschema.Schema{
		Description:         "Manages a Thing.",
		MarkdownDescription: "Manages a Thing.",
	}
}
