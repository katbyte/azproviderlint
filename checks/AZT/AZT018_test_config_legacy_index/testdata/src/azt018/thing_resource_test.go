package azt018

import "fmt"

type thing struct{}

func (thing) brackets(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  subnet_id = azurerm_virtual_network.test.subnet[0].id
  version   = 1.0
  first     = element(azurerm_subnet.test[*].id, 0)
}
`, n)
}

// want +7 `\.0 is an index written with a dot: write \[0\]`
// want +7 `\.0 is an index written with a dot: write \[0\]`
// want +7 `\.12 is an index written with a dot: write \[12\]`
func (thing) dots(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  subnet_id = azurerm_virtual_network.test.subnet.0.id
  key       = "${azurerm_storage_account.test.identity.0.principal_id}-key"
  last      = tolist(azurerm_thing.other.ids).12
}
`, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT018 - shows the old way on purpose
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  subnet_id = azurerm_virtual_network.test.subnet.0.id
}
`, n)
}
