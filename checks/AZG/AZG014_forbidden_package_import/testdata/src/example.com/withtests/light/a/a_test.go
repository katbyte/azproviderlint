package a

import (
	"example.com/withtests/heavy" // want `this package must not import example.com/withtests/heavy$`
	"example.com/withtests/other" // want `this package must not reach example.com/withtests/heavy, and this import does: example.com/withtests/other -> example.com/withtests/heavy$`
)

var (
	_ heavy.Thing
	_ = other.Shared
)
