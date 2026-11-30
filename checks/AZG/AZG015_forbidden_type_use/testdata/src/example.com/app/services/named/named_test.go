package named

import "example.com/app/clients"

// a test is left alone until the settings say otherwise
func exists(client *clients.Client) string { return client.Account.SubscriptionId }
