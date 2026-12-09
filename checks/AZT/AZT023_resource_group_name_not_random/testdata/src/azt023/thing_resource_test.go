package azt023

import "fmt"

type thing struct{}

func (thing) random(n int, name string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_resource_group" "filled" {
  name     = "%s"
  location = "%s"
}

resource "azurerm_resource_group" "worked_out" {
  name     = "acctestRG-${random_integer.test.result}"
  location = "%s"
}

resource "azurerm_resource_group" "local" {
  name     = local.name
  location = "%s"
}
`, n, "a", name, "a", "a", "a")
}

// want +4 `resource group name "acctest-rg" has no random part, so two runs of the test at once make the same group`
func (thing) fixed() string {
	return `
resource "azurerm_resource_group" "test" {
  name     = "acctest-rg"
  location = "westeurope"
}
`
}

// want +9 `resource group name "acctestRG-second" has no random part`
func (thing) fixedBesideRandom(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_resource_group" "second" {
  name     = "acctestRG-second"
  location = "%s"
}
`, n, "a", "a")
}

// a data source reads a group, and other kinds of resource are not this rule's
func (thing) others() string {
	return `
data "azurerm_resource_group" "test" {
  name = "acctest-rg"
}

resource "azurerm_thing" "test" {
  name = "acctest-thing"
}
`
}

func (thing) ignored() string {
	//azignore:AZT023 - the service makes this group itself, under this name
	return `
resource "azurerm_resource_group" "test" {
  name     = "NetworkWatcherRG"
  location = "westeurope"
}
`
}
