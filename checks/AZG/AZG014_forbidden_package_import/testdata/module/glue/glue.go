package glue // want package:`reaches example.com/heavy`

import "example.com/heavy"

// allowed by name
var _ heavy.Thing
