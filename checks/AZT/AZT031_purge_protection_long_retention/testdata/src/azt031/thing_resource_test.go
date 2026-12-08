package azt031

import "fmt"

type thing struct{}

// want +7 `purge_protection_enabled is on and soft_delete_retention_days is not set, so what the test leaves behind stays for 90 days: set it to 7, the shortest`
// want +12 `soft_delete_retention_days is 90 with purge protection on, so what the test leaves behind stays that long: set it to 7, the shortest`
// want +16 `soft_delete_retention_days is 8 with purge protection on`
func (thing) long(n int) string {
	return fmt.Sprintf(`
resource "azurerm_key_vault" "unset" {
  name                     = "acctestkv%d"
  purge_protection_enabled = true
}

resource "azurerm_key_vault" "long" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = 90
}

resource "azurerm_key_vault_managed_hardware_security_module" "long" {
  name                       = "acctesthsm%d"
  soft_delete_retention_days = 8
  purge_protection_enabled   = true
}
`, n, n, n)
}

// the shortest, purge protection off or not written as true, a retention that is filled in, and other kinds of resource
func (thing) fine(n, days int, purge bool) string {
	return fmt.Sprintf(`
resource "azurerm_key_vault" "short" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = 7
}

resource "azurerm_key_vault" "off" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = false
  soft_delete_retention_days = 90
}

resource "azurerm_key_vault" "unset" {
  name = "acctestkv%d"
}

resource "azurerm_key_vault" "filled" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = %d
}

resource "azurerm_key_vault" "filled_purge" {
  name                     = "acctestkv%d"
  purge_protection_enabled = %t
}

resource "azurerm_app_configuration" "test" {
  name                     = "acctestac%d"
  purge_protection_enabled = true
}
`, n, n, n, n, days, n, purge, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT031 - the long retention is what this test is for
	return fmt.Sprintf(`
resource "azurerm_key_vault" "test" {
  name                       = "acctestkv%d"
  purge_protection_enabled   = true
  soft_delete_retention_days = 90
}
`, n)
}
