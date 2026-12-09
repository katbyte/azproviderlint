package azt034

import "os"

const subscription = "ARM_SUBSCRIPTION_ID"

func tenant() string {
	return os.Getenv("ARM_TENANT_ID") // want `os\.Getenv\("ARM_TENANT_ID"\) reads the tenant from the environment: take it from data\.azurerm_client_config in the test's Terraform`
}

func subscriptionID() string {
	return os.Getenv(subscription) // want `os\.Getenv\("ARM_SUBSCRIPTION_ID"\) reads the subscription from the environment: take it from data\.azurerm_client_config in the test's Terraform, or data\.Subscriptions\.Primary in the Go`
}

func looked() string {
	value, _ := os.LookupEnv("ARM_TENANT_ID") // want `os\.LookupEnv\("ARM_TENANT_ID"\) reads the tenant from the environment`

	return value
}

// other variables, and a name worked out when the test runs
func others(name string) []string {
	return []string{
		os.Getenv("ARM_TEST_LOCATION"),
		os.Getenv("ARM_SUBSCRIPTION_ID_ALT"),
		os.Getenv("ARM_CLIENT_ID"),
		os.Getenv(name),
		os.ExpandEnv("ARM_TENANT_ID"),
	}
}
