package azt026

import "fmt"

type thing struct{}

// want +9 `%d after %\[2\]s takes the value after that one's, not the next unused value: number every placeholder in the string, or none`
func (thing) mixed(n int, location string) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
}

resource "azurerm_thing" "test" {
  name  = "acctest-%d"
  other = "acctest-%d"
}
`, n, location, n, n)
}

// want +5 `%t after %\[1\]d takes the value after that one's`
func (thing) mixedBare(n int, enabled bool) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name    = "acctest-%[1]d"
  enabled = %t
}
`, n, enabled)
}

// all plain, all numbered, and plain ones before the first numbered one are filled as they read
func (thing) fine(n int, location string) string {
	plain := fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
}
`, n, location)

	numbered := fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%[1]d"
  location = "%[2]s"
  tags     = { n = "%[1]d" }
}
`, n, location)

	before := fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name     = "acctestRG-%d"
  location = "%s"
  tags     = { n = "%[1]d", percent = "100%%" }
}
`, n, location)

	return plain + numbered + before
}

// a string nothing fills has no placeholders, whatever it looks like
func (thing) notFilled() string {
	return `
resource "azurerm_thing" "test" {
  name  = "acctest-%[1]d"
  other = "acctest-%d"
}
`
}

func (thing) ignored(n int) string {
	//azignore:AZT026 - the second value is the one wanted here
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name  = "acctest-%[1]d"
  other = "acctest-%d"
}
`, n, n)
}
