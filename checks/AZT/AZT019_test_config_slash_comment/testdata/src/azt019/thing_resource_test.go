package azt019

import "fmt"

type thing struct{}

func (thing) hash(n int) string {
	return fmt.Sprintf(`
# the group everything goes in
resource "azurerm_thing" "test" {
  name = "acctest-%d" # filled in
  url  = "https://example.com/a//b"

  /* a block
     comment */
}
`, n)
}

// want +4 `comment starts with //: start it with #`
// want +5 `comment starts with //: start it with #`
func (thing) slashes(n int) string {
	return fmt.Sprintf(`
// the group everything goes in
resource "azurerm_thing" "test" {
  name = "acctest-%d" // filled in
}
`, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT019 - copied as it is from the service's own docs
	return fmt.Sprintf(`
// the group everything goes in
resource "azurerm_thing" "test" {
  name = "acctest-%d"
}
`, n)
}
