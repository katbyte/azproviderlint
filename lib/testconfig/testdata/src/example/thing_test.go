package example

import "fmt"

type thing struct{}

// want +6 `block azurerm_thing`
// want +2 `config in basic: resource.azurerm_thing.test includes=1 unknown=enabled,id`
func (r thing) basic(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "test" {
  name    = "acctest-%d"
  enabled = %t
  id      = %[2]d

  nested {
    value = "a"
  }
}
`, r.template(n), n, true)
}

// want +3 `config in viaLocal: resource.azurerm_other.test includes=1 unknown=`
func (r thing) viaLocal(n int) string {
	template := r.template(n)
	return fmt.Sprintf(`
%s

resource "azurerm_other" "test" {
  name = "acctest-%d"
}
`, template, n)
}

// want +2 `config in template: provider.azurerm,resource.azurerm_resource_group.test includes=0 unknown=`
func (thing) template(n int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {}
}

resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, n, "westeurope")
}

// not Terraform, and Terraform that does not parse: neither is a config
func other() (string, string) {
	return "resource group", `
resource "azurerm_thing" "test" {
  name = 
}
`
}

// want +2 `config in escaped: resource.azurerm_thing.test includes=0 unknown=`
func escaped() string {
	return "resource \"azurerm_thing\" \"test\" {\n  name = \"a\"\n}\n"
}
