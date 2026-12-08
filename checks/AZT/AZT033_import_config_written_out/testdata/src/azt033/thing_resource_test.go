package azt033

import "fmt"

type thing struct{}

func (thing) basic(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "Standard"
}
`, n)
}

// want +10 `name is written out again in the import config: take it from azurerm_thing.test.name, so the two cannot drift apart`
// want +11 `sku is written out again in the import config: take it from azurerm_thing.test.sku`
// want +11 `capacity is written out again in the import config`
// want +11 `zones is written out again in the import config`
// want +11 `enabled is written out again in the import config`
func (r thing) writtenOut(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "import" {
  name                = "acctest-%d"
  resource_group_name = azurerm_thing.test.resource_group_name
  sku                 = "Standard"
  capacity            = 2
  zones               = ["1", "2"]
  enabled             = %t
}
`, r.basic(n), n, true)
}

// the first resource is in the same string, under a name of its own
// want +8 `name is written out again in the import config: take it from azurerm_thing.first.name`
func (thing) sameString(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "first" {
  name = "acctest-%d"
}

resource "azurerm_thing" "import" {
  name = "acctest-%d"
}
`, n, n)
}

// values taken from the first resource or from anything else, nested blocks, and what Terraform itself reads
func (r thing) fine(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "import" {
  name                = azurerm_thing.test.name
  resource_group_name = azurerm_resource_group.test.name
  sku                 = "${azurerm_thing.test.sku}"
  zones               = [azurerm_thing.test.zones[0]]
  location            = var.location
  count               = 1
  provider            = azurerm.alt

  network {
    address = "10.0.0.0/16"
  }
}
`, r.basic(n))
}

// with no first resource to be found there is nothing to take the values from
func (thing) alone(n int, template string) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "import" {
  name = "acctest-%d"
}

resource "azurerm_other" "test" {
  name = "acctest-%d"
}
`, template, n, n)
}

func (r thing) ignored(n int) string {
	//azignore:AZT033 - the first resource does not give its name back
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "import" {
  name = "acctest-%d"
}
`, r.basic(n), n)
}
