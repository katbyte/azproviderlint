package a_test

import (
	"example.com/withtests/heavy" // want `this package must not import example.com/withtests/heavy$`
	"example.com/withtests/light/testhelpers"
)

// shared test code is still how a test gets there
var (
	_ heavy.Thing
	_ = testhelpers.Shared
)
