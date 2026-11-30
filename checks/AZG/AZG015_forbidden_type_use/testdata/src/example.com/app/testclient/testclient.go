package testclient

import "example.com/app/clients"

// allowed by the settings
func Build() *clients.Client { return clients.New() }
