// Package check is a minimal stub of the provider's internal/acceptance/check for the analyzer tests.
package check

import "azt015/acceptance"

type that struct{}

type key struct{}

func That(name string) that { return that{} }

func (that) ExistsInAzure(r any) acceptance.TestCheckFunc { return nil }

func (that) Key(name string) key { return key{} }

func (key) HasValue(value string) acceptance.TestCheckFunc { return nil }

func (key) Exists() acceptance.TestCheckFunc { return nil }
