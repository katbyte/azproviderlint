package azt012

import (
	"testing"

	"azt012/acceptance"
	"azt012/check"
)

type ExampleDataSource struct{}

func (ExampleDataSource) basic(data acceptance.TestData) string { return "" }

func checks() any { return nil }

// a data source has nothing to import
func TestAccExampleDataSource_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).Key("example_property").HasValue("bar"),
				check.That(data.ResourceName).Key("example_optional_string").Exists(),
			),
		},
		data.ImportStep(), // want `step 2 of TestAccExampleDataSource_basic is an import step, and a data source has nothing to import - remove it`
	})
}

func TestAccExampleDataSource_unchecked(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTestInSequence(t, []acceptance.TestStep{
		{ // want `step 1 of TestAccExampleDataSource_unchecked checks no values - check what the data source reads, with check\.That\(data\.ResourceName\)\.Key\(\.\.\.\)`
			Config: r.basic(data),
		},
		{ // want `step 2 of TestAccExampleDataSource_unchecked checks no values`
			Config: r.basic(data),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
		{ // want `step 3 of TestAccExampleDataSource_unchecked checks no values`
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{ // want `step 4 of TestAccExampleDataSource_unchecked is an import step, and a data source has nothing to import - remove it`
			Config:            r.basic(data),
			ImportState:       true,
			ImportStateVerify: true,
		},

		// one value is enough, and a check kept in a function is taken to look at one
		{
			Config: r.basic(data),
			Check:  check.That(data.ResourceName).Key("name").Exists(),
		},
		{
			Config: r.basic(data),
			Check:  checks(),
		},

		// meant to fail, or only planned
		{
			Config:      r.basic(data),
			ExpectError: "not found",
		},
		{
			Config:   r.basic(data),
			PlanOnly: true,
		},
	})
}

// a data source run with the resource's runner is still a data source, by what its data is built for
func TestAccExampleLookup_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // want `step 1 of TestAccExampleLookup_basic checks no values`
			Config: r.basic(data),
		},
	})
}

// a data source's test is read whatever its function is called
func testAccExampleDataSource_inSequence(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")

	data.DataSourceTest(t, []acceptance.TestStep{
		{ // want `step 1 of testAccExampleDataSource_inSequence checks no values`
			Config: ExampleDataSource{}.basic(data),
		},
	})
}

// steps that are not written out where the test is run cannot be read
func TestAccExampleDataSource_built(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	steps := []acceptance.TestStep{{Config: ExampleDataSource{}.basic(data)}, data.ImportStep()}

	data.DataSourceTest(t, steps)
}
