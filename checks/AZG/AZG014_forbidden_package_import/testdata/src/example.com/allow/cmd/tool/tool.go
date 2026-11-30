package tool // want package:`reaches example.com/allow/heavy`

import "example.com/allow/heavy"

// let off with everything else under cmd
var _ heavy.Thing
