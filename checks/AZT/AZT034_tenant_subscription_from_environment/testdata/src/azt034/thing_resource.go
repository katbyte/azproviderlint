package azt034

import "os"

// only test files are looked at: the provider itself has to read these
func fromProvider() string {
	return os.Getenv("ARM_TENANT_ID") + os.Getenv("ARM_SUBSCRIPTION_ID")
}
