package azt024

import "fmt"

type thing struct{}

// want +11 `expiry is a date written out, "2026-12-31", and the test fails once it has passed: work it out from today in the Go and fill it in`
// want +11 `expiration_date is a date written out, "2030-01-01T00:00:00Z"`
// want +14 `end_time is a date written out`
// want +14 `end is a date written out`
// want +18 `not_after is a date written out`
// want +18 `expires_on is a date written out`
func (thing) writtenOut(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name            = "acctest-%d"
  start           = "2024-01-01"
  expiry          = "2026-12-31"
  expiration_date = "2030-01-01T00:00:00Z"

  schedule {
    start_time = "2024-01-01T00:00:00Z"
    end_time   = "2027-06-30T00:00:00Z"
    end        = "2027-06-30"
  }

  certificate {
    not_before_date = "2024-01-01T00:00:00Z"
    not_after       = "2027-06-30T00:00:00Z"
    expires_on      = "2027-06-30 00:00:00"
  }
}
`, n)
}

// a date that is filled in or worked out, a length of time, and a property that does not say when something ends
func (thing) fine(n int, expiry string) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name            = "acctest-%d"
  expiry          = "%s"
  expiration_date = timeadd(timestamp(), "24h")
  end_date        = "%sT00:00:00Z"
  expiry_period   = "P30D"
  expired         = false
  endpoint        = "2026-12-31"
  not_before_date = "2024-01-01T00:00:00Z"
  backend         = "2026-12-31"
}
`, n, expiry, expiry)
}

func (thing) ignored(n int) string {
	//azignore:AZT024 - a date in the past is what this test is for
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name            = "acctest-%d"
  expiration_date = "2020-01-01T00:00:00Z"
}
`, n)
}
