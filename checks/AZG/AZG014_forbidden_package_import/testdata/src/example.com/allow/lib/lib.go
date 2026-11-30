package lib // want package:`reaches example.com/allow/heavy`

import "example.com/allow/glue" // want `this package must not reach example.com/allow/heavy, and this import does: example.com/allow/glue -> example.com/allow/heavy$`

// a package that is let off still gets there, so importing it is reported
var _ = glue.Shared

func Shared() {}
