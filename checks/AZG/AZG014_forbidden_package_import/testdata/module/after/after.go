package after // want package:`reaches example.com/heavy`

import "example.com/own/direct"

// direct is this module's and reported where it goes wrong, so not again here
var _ = direct.Shared
