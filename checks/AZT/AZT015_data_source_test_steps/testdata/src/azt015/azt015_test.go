package azt015

import (
	"testing"

	"azt015/acceptance"
	"azt015/check"
)

type ExampleDataSource struct{}

func (ExampleDataSource) basic(data acceptance.TestData) string { return "" }

func checks() acceptance.TestCheckFunc { return nil }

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
		data.ImportStep(), // want `a data source has nothing to import - remove the import step`
	})
}

func TestAccExampleDataSource_unchecked(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTestInSequence(t, []acceptance.TestStep{
		{ // want `this step of a data source's test checks no values - check what it reads, with check\.That\(data\.ResourceName\)\.Key\(\.\.\.\)`
			Config: r.basic(data),
		},
		{ // want `this step of a data source's test checks no values`
			Config: r.basic(data),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
		{ // want `this step of a data source's test checks no values`
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
		},
		{ // want `a data source has nothing to import - remove the import step`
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

// a resource's test is another check's to read
func TestAccExample_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_example", "test")

	data.ResourceTest(t, ExampleDataSource{}, []acceptance.TestStep{
		{
			Config: ExampleDataSource{}.basic(data),
		},
		data.ImportStep(),
	})
}

// steps that are not written out where the test is run cannot be read
func TestAccExampleDataSource_built(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	steps := []acceptance.TestStep{{Config: ExampleDataSource{}.basic(data)}, data.ImportStep()}

	data.DataSourceTest(t, steps)
}
