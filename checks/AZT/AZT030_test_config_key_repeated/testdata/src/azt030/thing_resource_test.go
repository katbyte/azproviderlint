package azt030

import "fmt"

type thing struct{}

// want +13 `key "environment" is in this map twice, and only the last one counts: take one out`
// want +15 `key "a" is in this map twice`
// want +18 `key "Key One" is in this map twice`
// want +18 `key "Key One" is in this map twice`
// want +21 `key "x" is in this map twice`
func (thing) twice(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "test"
    cost_center = "a"
    environment = "production"
  }

  quoted = { "a" = 1, b = 2, a = 3 }

  thrice = {
    "Key One" = 1
    "Key One" = 2
    "Key One" = 3
  }

  setting {
    inner = [{ x = 1, y = 2 }, { x = 1, x = 2 }]
  }
}
`, n)
}

// the same key in two maps, keys that differ by case, and keys that are filled in or worked out
func (thing) fine(n int, key string) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "test"
    Environment = "test"
    nested      = { environment = "test" }
  }

  other = {
    environment = "test"
  }

  filled = {
    "%s"         = 1
    "%s"         = 2
    "key-%d"     = 3
    "key-%d"     = 4
    (var.name)   = 5
    (var.name)   = 6
    "${var.a}-b" = 7
    "${var.a}-b" = 8
  }

  empty = {}
}
`, n, key, key, n, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT030 - the service is sent both, to check it takes the last
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name = "acctest-%d"

  tags = {
    environment = "test"
    environment = "production"
  }
}
`, n)
}
