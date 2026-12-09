// Package azt022 holds a resource whose tests run the harness themselves.
package azt022

import "github.com/hashicorp/terraform-plugin-testing/helper/resource"

// outside a test file a call is not a test's
func run(t resource.T) {
	resource.Test(t, resource.TestCase{})
}
