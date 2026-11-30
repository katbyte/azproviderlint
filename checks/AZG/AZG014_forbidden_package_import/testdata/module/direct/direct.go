package direct // want package:`reaches example.com/heavy`

import "example.com/heavy" // want `this package must not import example.com/heavy$`

var _ heavy.Thing

func Shared() {}
