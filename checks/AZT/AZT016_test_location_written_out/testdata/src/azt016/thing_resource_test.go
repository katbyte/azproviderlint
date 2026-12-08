package azt016

import "fmt"

type thing struct{}

func (thing) filled(n int, location string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_thing" "test" {
  name     = "acctest-%d"
  location = azurerm_resource_group.test.location

  replica {
    location = %q
  }
}

resource "azurerm_dns_zone" "test" {
  name     = "acctest%d.com"
  location = "global"
}

resource "azurerm_traffic_manager_profile" "test" {
  name     = "acctest-%d"
  location = "Global"
}
`, n, location, n, location, n, n)
}

// want +6 `location "westus" is written out: fill it in from the regions the tests are set to run in, such as data.Locations.Primary`
// want +13 `location "UK South" is written out`
func (thing) writtenOut(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "westus"
}

resource "azurerm_thing" "test" {
  name     = "acctest-%d"
  location = azurerm_resource_group.test.location

  replica {
    location = "UK South"
  }
}
`, n, n)
}

// only the property named location is looked at: others hold things that are not regions
func (thing) otherNames(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name          = "acctest-%d"
  data_location = "United States"
}
`, n)
}

// a region typed out in the Go that fills the location is written out all the same
const region = "northeurope"

func (thing) filledWithRegion(n int, location string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_thing" "test" {
  name     = "acctest-%[1]d"
  location = %[3]q

  replica {
    location = "%[4]s"
  }

  other {
    location = "%[5]s"
  }

  joined {
    location = "%[2]s-suffix"
  }
}
`, n, "westeurope", region, location, "global") // want `location is filled in with "westeurope", which is written out: fill it in from the regions the tests are set to run in, such as data.Locations.Primary` `location is filled in with "northeurope", which is written out`
}

func (thing) ignored(n int) string {
	//azignore:AZT016 - the only region this is offered in
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "westcentralus"
}
`, n)
}
