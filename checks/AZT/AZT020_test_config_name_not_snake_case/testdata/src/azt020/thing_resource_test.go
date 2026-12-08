package azt020

import "fmt"

type thing struct{}

func (thing) snake(n int) string {
	return fmt.Sprintf(`
variable "primary_location" {}

locals {
  resource_name = "acctest-%d"
}

resource "azurerm_thing" "test" {
  name = local.resource_name
}

resource "azurerm_thing" "test2" {
  name = "acctest2-%d"
}

resource "azurerm_thing" "second_one" {
  name = "acctest3-%d"
}

data "azurerm_thing" "existing" {
  name = azurerm_thing.test.name
}

output "thing_id" {
  value = azurerm_thing.test.id
}
`, n, n, n)
}

// want +9 `variable name "primaryLocation" is not snake_case`
// want +11 `local name "resourceName" is not snake_case`
// want +13 `resource name "test-2" is not snake_case`
// want +16 `resource name "Test" is not snake_case`
// want +19 `data name "existing__one" is not snake_case`
// want +22 `output name "thingID" is not snake_case`
// want +25 `module name "Network" is not snake_case`
func (thing) notSnake(n int) string {
	return fmt.Sprintf(`
variable "primaryLocation" {}

locals {
  resourceName = "acctest-%d"
}

resource "azurerm_thing" "test-2" {
  name = local.resourceName
}

resource "azurerm_thing" "Test" {
  name = "acctest2-%d"
}

data "azurerm_thing" "existing__one" {
  name = "a"
}

output "thingID" {
  value = azurerm_thing.Test.id
}

module "Network" {
  source = "./network"
}
`, n, n)
}

// a name with a part filled in at run time is not known here
func (thing) filled(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test%d" {
  name = "acctest-%d"
}
`, n, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT020 - the name is what the test is about
	return fmt.Sprintf(`
resource "azurerm_thing" "Test" {
  name = "acctest-%d"
}
`, n)
}
