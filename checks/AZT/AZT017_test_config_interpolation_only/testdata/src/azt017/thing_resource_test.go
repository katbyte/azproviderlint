package azt017

import "fmt"

type thing struct{}

func (thing) plain(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = azurerm_resource_group.test.name
  joined              = "${azurerm_resource_group.test.name}-suffix"
  both                = "${local.a}${local.b}"

  tags = {
    "${local.key}" = "a"
  }
}
`, n)
}

// want +8 `"\$\{azurerm_resource_group.test.name\}" is one expression in quotes: write azurerm_resource_group.test.name`
// want +8 `"\$\{azurerm_subnet.a.id\}" is one expression in quotes: write azurerm_subnet.a.id`
// want +8 `"\$\{%d\}" is one expression in quotes: write %d`
// want +10 `"\$\{local.env\}" is one expression in quotes: write local.env`
func (thing) wrapped(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name                = "acctest-%d"
  resource_group_name = "${azurerm_resource_group.test.name}"
  subnet_ids          = ["${azurerm_subnet.a.id}", azurerm_subnet.b.id]
  count               = "${%d}"

  tags = {
    env = "${local.env}"
  }
}
`, n, n)
}

// reported, but a string with escapes in it is left for a person to fix
// want +2 `"\$\{local.name\}" is one expression in quotes: write local.name`
func (thing) escaped() string {
	return "resource \"azurerm_thing\" \"test\" {\n  name = \"${local.name}\"\n}\n"
}

func (thing) ignored(n int) string {
	//azignore:AZT017 - shows the old way on purpose
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "${local.name}"
  size = %d
}
`, n)
}
