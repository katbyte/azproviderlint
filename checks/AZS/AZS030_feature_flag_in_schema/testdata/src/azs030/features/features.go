// Package features stands in for a provider's feature flags.
package features

func FivePointOh() bool { return false }

func SixPointOh() bool { return false }

// DeprecatedInSixPointOh gives the message only once the version is out, and is made to be used inside a schema.
func DeprecatedInSixPointOh(message string) string { return message }

// EnhancedValidationEnabled is a setting, not a version flag.
func EnhancedValidationEnabled() bool { return false }
