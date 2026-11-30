package sub // want package:`reaches example.com/allow/heavy`

import "example.com/allow/heavy" // want `this package must not import example.com/allow/heavy$`

// a name with no /... on the end lets off that package and not the ones under it
var _ heavy.Thing
