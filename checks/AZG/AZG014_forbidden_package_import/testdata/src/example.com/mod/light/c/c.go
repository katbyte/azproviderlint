package c // want package:`reaches example.com/mod/heavy`

import "example.com/mod/light/fixtures" // want `example.com/mod/light/fixtures is for tests only, and this is not a test file$`

var _ = fixtures.Shared

func Shared() {}
