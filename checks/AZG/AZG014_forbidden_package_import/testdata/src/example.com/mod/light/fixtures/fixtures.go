package fixtures // want package:`reaches example.com/mod/heavy`

import (
	"example.com/mod/heavy"
	"example.com/mod/other"
)

// shared test code, which the settings allow, so it may get there by any way
var (
	_ heavy.Thing
	_ = other.Shared
)

func Shared() {}
