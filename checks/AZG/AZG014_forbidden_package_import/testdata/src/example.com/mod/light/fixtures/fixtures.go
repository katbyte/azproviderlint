package fixtures // want package:`reaches example.com/mod/heavy`

import (
	"example.com/mod/heavy"
	"example.com/mod/other"
)

// the settings name this as shared test code, which may get there by any way
var (
	_ heavy.Thing
	_ = other.Shared
)

func Shared() {}
