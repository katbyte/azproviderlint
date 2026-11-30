package a // want package:`reaches example.com/mod/heavy`

import (
	"example.com/mod/heavy" // want `this package must not import example.com/mod/heavy$`
	"example.com/mod/other" // want `this package must not reach example.com/mod/heavy, and this import does: example.com/mod/other -> example.com/mod/heavy$`
)

var (
	_ heavy.Thing
	_ = other.Shared
)
