package azt021

import "fmt"

type thing struct{}

func (thing) bare(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  provider = azurerm.alt
  name     = "acctest-%d"

  depends_on = [azurerm_thing.other]

  lifecycle {
    ignore_changes       = [tags, cidrs]
    replace_triggered_by = [azurerm_thing.other.id]
  }

  setting {
    depends_on = "not the one terraform reads"
  }
}
`, n)
}

// want +8 `provider names "azurerm.alt" in quotes: write azurerm.alt`
// want +10 `depends_on names "azurerm_thing.other" in quotes: write azurerm_thing.other`
// want +12 `ignore_changes names "cidrs" in quotes: write cidrs`
// want +12 `replace_triggered_by names "azurerm_thing.other.id" in quotes: write azurerm_thing.other.id`
// want +17 `depends_on names "azurerm_thing.test" in quotes: write azurerm_thing.test`
func (thing) quoted(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  provider = "azurerm.alt"
  name     = "acctest-%d"

  depends_on = ["azurerm_thing.other", azurerm_thing.third]

  lifecycle {
    ignore_changes       = ["cidrs"]
    replace_triggered_by = ["azurerm_thing.other.id"]
  }
}

data "azurerm_thing" "test" {
  name       = "a"
  depends_on = "azurerm_thing.test"
}
`, n)
}

// reported, but what is in the quotes is not something that can be written without them, so it is left for a person
// want +7 `ignore_changes names "tags\[\\"env\\"\]" in quotes`
func (thing) notAName(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    ignore_changes = ["tags[\"env\"]"]
  }
}
`, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT021 - shows the old way on purpose
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    ignore_changes = ["cidrs"]
  }
}
`, n)
}
