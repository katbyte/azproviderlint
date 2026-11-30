package newfolder // want package:`reaches example.com/allow/heavy`

import "example.com/allow/heavy" // want `this package must not import example.com/allow/heavy$`

// nobody listed this folder, and it is checked all the same
var _ heavy.Thing
