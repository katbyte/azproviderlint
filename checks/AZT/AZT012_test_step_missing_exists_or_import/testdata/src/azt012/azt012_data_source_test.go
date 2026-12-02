package azt012

import (
	"testing"

	"azt012/acceptance"
	"azt012/check"
)

type ExampleDataSource struct{}

func (ExampleDataSource) basic(data acceptance.TestData) string { return "" }

func (ExampleDataSource) template(data acceptance.TestData) string { return "" }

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
		{ // want `step 3 of TestAccExampleDataSource_basic is an import step, and a data source has nothing to import - remove it`
			Config:            r.basic(data),
			ImportState:       true,
			ImportStateVerify: true,
		},
	})
}

// no step looks at a value: a check that is missing, empty, or only asks whether the resource is there
func TestAccExampleDataSource_unchecked(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTestInSequence(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
		{
			Config: r.basic(data),
			Check:  acceptance.ComposeTestCheckFunc(),
		},
		{ // want `step 3 of TestAccExampleDataSource_unchecked checks no values, and no other step does - check what the data source reads, with check\.That\(data\.ResourceName\)\.Key\(\.\.\.\)`
			Config: r.basic(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
			),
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

// a step that only sets things up, before the one that reads them, has nothing to check
func TestAccExampleDataSource_setUpFirst(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: r.template(data),
		},
		{
			Config: r.basic(data),
			Check:  check.That(data.ResourceName).Key("name").Exists(),
		},
	})
}

// a check kept in a function is taken to look at a value
func TestAccExampleDataSource_checksElsewhere(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: ExampleDataSource{}.basic(data),
			Check:  checks(),
		},
	})
}

// and so are checks kept in a list
func TestAccExampleDataSource_checksInAList(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	list := []any{check.That(data.ResourceName).Key("name").Exists()}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: ExampleDataSource{}.basic(data),
			Check:  acceptance.ComposeTestCheckFunc(list...),
		},
	})
}

// a data source run with the resource's runner is still a data source, by what its data is built for
func TestAccExampleLookup_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{ // want `step 1 of TestAccExampleLookup_basic checks no values, and no other step does`
			Config: r.basic(data),
		},
	})
}

// and a resource run with the data source's runner is not one: its import step imports the resource
func TestAccExample_wrongRunner(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_example", "test")
	r := ExampleDataSource{}

	data.DataSourceTest(t, []acceptance.TestStep{
		{
			Config: r.basic(data),
		},
		data.ImportStep(),
	})
}

// each test goes by its own data when a function builds both
func TestAccExample_withDataSource(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_example", "test")
	dataSource := acceptance.BuildTestData(t, "data.azurerm_example", "test")
	r := ExampleDataSource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.basic(data),
			Check:  check.That(data.ResourceName).ExistsInAzure(r),
		},
		data.ImportStep(),

		// the data source reading the resource: nothing about the resource is new, so there is nothing to import
		{
			Config: r.basic(data),
			Check:  check.That(dataSource.ResourceName).Key("name").HasValue("example"),
		},
	})

	dataSource.DataSourceTest(t, []acceptance.TestStep{
		{ // want `step 1 of TestAccExample_withDataSource checks no values, and no other step does`
			Config: r.basic(dataSource),
		},
	})
}

// a data source's test is read whatever its function is called, and by its runner when its data is handed in
func testAccExampleDataSource_inSequence(t *testing.T, data acceptance.TestData) {
	data.DataSourceTest(t, []acceptance.TestStep{
		{ // want `step 1 of testAccExampleDataSource_inSequence checks no values, and no other step does`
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
