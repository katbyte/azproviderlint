// Package commonids stands in for the ID validators a provider's helper libraries keep.
package commonids

func ValidateSubnetID(any, string) ([]string, []error) { return nil, nil }

func ValidateResourceIDOrEmpty(any, string) ([]string, []error) { return nil, nil }

func ValidateTenantUUID(any, string) ([]string, []error) { return nil, nil }

func SubnetIDValidator() any { return nil }
