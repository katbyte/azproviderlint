// Package check is a minimal stub of the provider's internal/acceptance/check for the analyzer tests.
package check

type that struct{}

type key struct{}

func That(name string) that { return that{} }

func (that) ExistsInAzure(r any) any { return nil }

func (that) Key(name string) key { return key{} }

func (key) HasValue(value string) any { return nil }

func (key) Exists() any { return nil }
