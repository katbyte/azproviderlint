package e // want package:`reaches example.com/mod/heavier, example.com/mod/heavy`

import (
	"example.com/mod/heavier" // want `this package must not import example.com/mod/heavier$`
	"example.com/mod/heavy"   // want `this package must not import example.com/mod/heavy$`
)

// two rules forbid heavy here, which is said once
var (
	_ heavier.Thing
	_ heavy.Thing
)
