package azt032

import "fmt"

type thing struct{}

// want +11 `depends_on names azurerm_resource_group.test, which this resource already refers to, so it adds nothing: take it out`
// want +24 `depends_on names azurerm_subnet.test, which this resource already refers to`
// want +24 `depends_on names data.azurerm_key_vault.test, which this resource already refers to`
// want +24 `depends_on names azurerm_thing.test, which this resource already refers to`
// want +24 `depends_on names module.network, which this resource already refers to`
func (thing) redundant(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name

  depends_on = [azurerm_resource_group.test]
}

resource "azurerm_thing" "nested" {
  name = "acctest-%d"

  network {
    subnet_ids = [for s in azurerm_subnet.test : s.id]
    vault_id   = "${data.azurerm_key_vault.test.id}/x"
    first_id   = azurerm_thing.test[0].id
    module_id  = module.network.id
  }

  depends_on = [
    azurerm_subnet.test,
    data.azurerm_key_vault.test,
    azurerm_thing.test[0],
    module.network,
    azurerm_role_assignment.test,
  ]
}
`, n, n)
}

// an entry the resource does not refer to, one reached only through another resource, one in quotes, and a data source's depends_on
func (thing) fine(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  subnet_id = azurerm_subnet.test.id
  vault_id  = azurerm_key_vault.test.id
  enabled   = %t

  depends_on = [azurerm_role_assignment.test, azurerm_virtual_network.test, "azurerm_subnet.test", data.azurerm_key_vault.test]
}

resource "azurerm_thing" "none" {
  name = "acctest-%d"
}

data "azurerm_thing" "test" {
  name = azurerm_thing.test.name

  depends_on = [azurerm_thing.test]
}
`, n, true, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT032 - kept to show what the docs example looks like
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name

  depends_on = [azurerm_resource_group.test]
}
`, n)
}
