package acceptance

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// the helpers' own tests call the harness as well
func TestAccHelpers_run(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{})
}
