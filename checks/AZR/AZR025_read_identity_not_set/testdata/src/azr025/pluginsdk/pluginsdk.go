// Package pluginsdk mirrors terraform-provider-azurerm's internal/tf/pluginsdk type aliases.
package pluginsdk

import "azr025/schema"

type (
	Schema       = schema.Schema
	Resource     = schema.Resource
	ResourceData = schema.ResourceData
)

const (
	TypeBool   = schema.TypeBool
	TypeInt    = schema.TypeInt
	TypeFloat  = schema.TypeFloat
	TypeString = schema.TypeString
	TypeList   = schema.TypeList
	TypeSet    = schema.TypeSet
	TypeMap    = schema.TypeMap
)

func GetWriteOnly(d *ResourceData, name string, kind any) (*string, error) { return nil, nil }

func SetResourceIdentityData(d *ResourceData, id any) error { return nil }
