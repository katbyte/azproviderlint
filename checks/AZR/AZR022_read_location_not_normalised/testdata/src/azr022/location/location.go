// Package location is a minimal stub of go-azure-helpers' resourcemanager/location for the analyzer tests.
package location

func Normalize(input string) string { return input }

func NormalizeNilable(input *string) string { return "" }
