package other // want package:`reaches example.com/mod/heavy`

import "example.com/mod/heavy"

var _ heavy.Thing

func Shared() {}
