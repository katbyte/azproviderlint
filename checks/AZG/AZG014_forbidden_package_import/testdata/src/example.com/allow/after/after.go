package after // want package:`reaches example.com/allow/heavy`

import "example.com/allow/lib"

// reported where lib goes wrong, not again here
var _ = lib.Shared
