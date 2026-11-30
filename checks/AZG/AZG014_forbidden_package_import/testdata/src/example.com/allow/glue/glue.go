package glue // want package:`reaches example.com/allow/heavy`

import "example.com/allow/heavy"

// let off by name
var _ heavy.Thing

func Shared() {}
