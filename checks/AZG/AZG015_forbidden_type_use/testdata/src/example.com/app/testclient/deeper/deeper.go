package deeper

import "example.com/app/clients"

// testclient is allowed by name, which does not take in the packages under it
var _ *clients.Client // want `clients.Client must not be used here: use the lookups$`
