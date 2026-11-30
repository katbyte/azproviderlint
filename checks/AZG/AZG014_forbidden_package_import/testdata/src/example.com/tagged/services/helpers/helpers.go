// Package helpers is shared test code that is allowed heavy, so what imports it is reported.
package helpers

import "example.com/tagged/heavy"

func Help() { heavy.Everything() }
