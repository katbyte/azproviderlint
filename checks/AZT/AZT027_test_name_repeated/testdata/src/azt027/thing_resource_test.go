package azt027

import "fmt"

type thing struct{}

// want +12 `resource_group_name repeats the name of azurerm_resource_group.test: write azurerm_resource_group.test.name, so Terraform knows one comes after the other`
// want +18 `storage_account_name repeats the name of azurerm_storage_account.test: write azurerm_storage_account.test.name`
// want +22 `name repeats the name of azurerm_storage_account.test: write azurerm_storage_account.test.name`
func (thing) repeated(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = "acctestRG-%d"
}

resource "azurerm_thing" "test" {
  name = "acctest-%d"

  backup {
    storage_account_name = "acctestsa%d"
  }
}

data "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = azurerm_resource_group.test.name
}
`, n, "a", n, n, n, n, n)
}

// want +9 `name repeats the name of azurerm_resource_group.test`
func (thing) repeatedNumbered(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

data "azurerm_resource_group" "test" {
  name = "acctestRG-%[1]d"
}
`, n, "a")
}

func (thing) template(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, n, "a")
}

// the group is in the config this one includes
// want +7 `resource_group_name repeats the name of azurerm_resource_group.test`
func (r thing) repeatedFromInclude(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = "acctestRG-%d"
}
`, r.template(n), n, n)
}

// a reference, a name filled with another value, a name no resource in the config has, and a resource's own name
func (thing) fine(n, other int, name string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

resource "azurerm_storage_account" "test" {
  name                = "acctestsa%d"
  resource_group_name = azurerm_resource_group.test.name
  account_name        = "acctestsa%d"
}

resource "azurerm_thing" "test" {
  name                 = "acctest-%d"
  resource_group_name  = "acctestRG-%d"
  storage_account_name = "%s"
  virtual_network_name = "acctestRG-%d"
  display_name         = "acctestRG-%d"
}

data "azurerm_storage_account" "existing" {
  name                = "existingsa"
  resource_group_name = "existing-rg"
}

data "azurerm_thing" "test" {
  name = "acctestRG-%d"
}
`, n, "a", n, n, n, other, name, n, n, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT027 - reading the group by name is what this test is for
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}

data "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, n, "a", n)
}
