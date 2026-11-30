package account

import "example.com/app/clients"

// the settings allow everything under clients
func From(meta any) *clients.Account { return meta.(*clients.Client).Account }
