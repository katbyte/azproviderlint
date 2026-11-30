package a_test

import (
	"example.com/withtests/heavy" // want `this package must not import example.com/withtests/heavy$`
	"example.com/withtests/light/testhelpers" // want `this package must not reach example.com/withtests/heavy, and this import does: example.com/withtests/light/testhelpers -> example.com/withtests/heavy$`
)

// with tests checked, a test may not get there through an allowed package either
var (
	_ heavy.Thing
	_ = testhelpers.Shared
)
