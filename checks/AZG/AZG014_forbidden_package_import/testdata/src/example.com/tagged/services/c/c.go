// Package c gets to heavy only when built with the tag, through a file of another package that is left out without it.
package c

import "example.com/tagged/chain" // want `this package must not reach example\.com/tagged/heavy when built with -tags=slim, and this import does: example\.com/tagged/chain -> example\.com/tagged/onlyslim -> example\.com/tagged/heavy`

func C() { chain.Run() }
