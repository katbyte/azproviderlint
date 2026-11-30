// Package validation is a minimal stub of the plugin SDK's helper/validation for the analyzer tests.
package validation

import "azn007/schema"

func IsUUID(any, string) ([]string, []error) { return nil, nil }

func StringIsNotEmpty(any, string) ([]string, []error) { return nil, nil }

func Any(checks ...schema.SchemaValidateFunc) schema.SchemaValidateFunc { return nil }
