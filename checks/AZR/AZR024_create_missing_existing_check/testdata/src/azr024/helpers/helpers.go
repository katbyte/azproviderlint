// Package helpers stands in for a package of code several resources share.
package helpers

import (
	"context"

	"azr024/sdk"
	"azr024/tf"
)

// CreateVariable is a whole create, shared by the resources that differ only in a type.
func CreateVariable(kind string) error {
	return requireNew(kind)
}

func requireNew(kind string) error { return tf.ImportAsExistsError("azurerm_variable_"+kind, "id") }

// CreateUnchecked is a shared create with no check in it.
func CreateUnchecked(kind string) error { return nil }

// Base is what resources of one family are built on.
type Base struct{}

func (Base) CreateFunc(resourceType string) sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			return metadata.ResourceRequiresImport(resourceType, nil)
		},
	}
}
