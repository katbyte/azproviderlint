package unnamed

import "example.com/app/testclient"

// the type is never named, and its package never imported, but it is used all the same
func subscription() string {
	client := testclient.Build()
	client.Stop() // want `clients.Client must not be used here: use the lookups$`

	return client.Account.SubscriptionId // want `clients.Client must not be used here: use the lookups$`
}

// handing the value on is not a use of it
func pass() { take(testclient.Build()) }

func take(any) {}
