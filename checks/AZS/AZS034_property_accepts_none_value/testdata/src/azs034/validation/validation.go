// Package validation is a minimal stub of the plugin SDK's helper/validation for the analyzer tests.
package validation

import "azs034/schema"

func StringInSlice(valid []string, ignoreCase bool) schema.SchemaValidateFunc { return nil }

func StringNotInSlice(invalid []string, ignoreCase bool) schema.SchemaValidateFunc { return nil }

func Any(checks ...schema.SchemaValidateFunc) schema.SchemaValidateFunc { return nil }
