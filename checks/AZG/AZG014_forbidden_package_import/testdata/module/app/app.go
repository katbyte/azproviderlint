package app // want package:`reaches example.com/heavy`

import "example.com/lib" // want `this package must not reach example.com/heavy, and this import does: example.com/lib -> example.com/heavy$`

// lib is another module's, where nothing is reported, so the report is made here
var _ = lib.Shared
