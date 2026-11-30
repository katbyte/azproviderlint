package named

import "example.com/app/clients"

// the settings have this rule leave tests alone
func exists(client *clients.Client) string { return client.Account.SubscriptionId }
