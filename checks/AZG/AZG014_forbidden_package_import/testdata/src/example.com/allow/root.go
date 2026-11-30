package allow // want package:`reaches example.com/allow/heavy`

import "example.com/allow/heavy"

// let off by name, which lets off this package alone
var _ heavy.Thing
