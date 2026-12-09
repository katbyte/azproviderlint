// Package acceptance is a minimal stub of the provider's own test helpers.
package acceptance

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

type TestStep = resource.TestStep

type TestData struct{}

func BuildTestData(t *testing.T, resourceType, resourceLabel string) TestData {
	return TestData{}
}

// ResourceTest is where the harness is meant to be called from
func (TestData) ResourceTest(t *testing.T, steps []TestStep) {
	resource.ParallelTest(t, resource.TestCase{Steps: steps})
}
