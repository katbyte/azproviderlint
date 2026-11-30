package c // want package:`reaches example.com/mod/heavy`

import "example.com/mod/light/fixtures" // want `this package must not reach example.com/mod/heavy, and this import does: example.com/mod/light/fixtures -> example.com/mod/heavy$`

// only a test may import shared test code that gets there, as this rule leaves a test's imports alone

var _ = fixtures.Shared

func Shared() {}
