package account

import "example.com/app/clients"

// the settings allow the folder, which takes in the packages under it
func From(meta any) *clients.Account { return meta.(*clients.Client).Account }
