package azt022

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azurerm/internal/acceptance"
)

func TestAccThing_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_thing", "test")

	data.ResourceTest(t, []acceptance.TestStep{
		{Config: "a"},
	})
}

func TestAccThing_direct(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{ // want `resource.ParallelTest is called by the test itself: run it through internal/acceptance, as in data.ResourceTest, so nothing the helpers add is missed`
		Steps: []resource.TestStep{
			{Config: "a"},
		},
	})
}

func TestAccThing_directInOrder(t *testing.T) {
	resource.Test(t, resource.TestCase{}) // want `resource.Test is called by the test itself`
}

// a unit test on the harness runs no Terraform against Azure, so there is nothing for the helpers to add
func TestThing_unit(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{})
}

// a step that queries is how a list resource is tested, and the helpers cannot run one yet
func TestAccThing_list(t *testing.T) {
	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{Config: "a"},
			{Query: true, Config: "b"},
		},
	})
}
