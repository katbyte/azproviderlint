package afterc // want package:`reaches example.com/mod/heavy`

import "example.com/mod/light/c"

// reported where the shared test code is imported, not again here
var _ = c.Shared
