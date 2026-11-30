// Package validation is a minimal stub of the plugin SDK's helper/validation, and a provider's own, for the analyzer tests.
package validation

import "azn006/schema"

func StringIsBase64(any, string) ([]string, []error) { return nil, nil }

func Base64EncodedString(any, string) ([]string, []error) { return nil, nil }

func StringIsNotEmpty(any, string) ([]string, []error) { return nil, nil }

func All(checks ...schema.SchemaValidateFunc) schema.SchemaValidateFunc { return nil }
