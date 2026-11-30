package testhelpers // want package:`reaches example.com/withtests/heavy`

import "example.com/withtests/heavy"

var _ heavy.Thing

func Shared() {}
