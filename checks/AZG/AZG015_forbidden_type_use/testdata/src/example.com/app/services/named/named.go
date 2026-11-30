package named

import "example.com/app/clients"

type holder struct {
	client *clients.Client // want `clients.Client must not be used here: use the lookups$`
}

var all map[string][]*clients.Client // want `clients.Client must not be used here: use the lookups$`

func param(c *clients.Client) {} // want `clients.Client must not be used here: use the lookups$`

func result() *clients.Client { return nil } // want `clients.Client must not be used here: use the lookups$`

func assert(meta any) bool {
	_, ok := meta.(*clients.Client) // want `clients.Client must not be used here: use the lookups$`

	return ok
}

func literal() any {
	return clients.Client{} // want `clients.Client must not be used here: use the lookups$`
}

// one report for the expression, not one for the field and another for the type inside it
func field(meta any) string {
	return meta.(*clients.Client).Account.SubscriptionId // want `clients.Client must not be used here: use the lookups$`
}

// another type of the same package is not forbidden
var _ clients.Other
