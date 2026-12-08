package azt015

import "fmt"

type thing struct{}

func (thing) named(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_resource_group" "upper" {
  name     = "ACCTEST-rg-%d"
  location = "%s"
}
`, n, "a", n, "a")
}

// want +5 `resource group name "example-resources-%d" does not start with acctest, so the clean-up of what tests leave behind will not find it`
// want +9 `resource group name "rg" does not start with acctest`
func (thing) notNamed(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "example-resources-%d"
  location = "%s"
}

resource "azurerm_resource_group" "plain" {
  name     = "rg"
  location = "%s"
}
`, n, "a", "a")
}

// a name that is filled in or worked out says nothing here, and nor does a data source or another kind of resource
func (thing) unknown(n int, name string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "filled" {
  name     = "%s"
  location = "%s"
}

resource "azurerm_resource_group" "value" {
  name     = %q
  location = "%s"
}

resource "azurerm_resource_group" "partly" {
  name     = "acc%s"
  location = "%s"
}

resource "azurerm_resource_group" "local" {
  name     = local.name
  location = "%s"
}

data "azurerm_resource_group" "existing" {
  name = "production"
}

resource "azurerm_storage_account" "test" {
  name = "sa%d"
}
`, name, "a", name, "a", "test", "a", "a", n)
}

func (thing) ignored(n int) string {
	//azignore:AZT015 - made by hand before the test, and removed by it
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "example-%d"
  location = "%s"
}
`, n, "a")
}
