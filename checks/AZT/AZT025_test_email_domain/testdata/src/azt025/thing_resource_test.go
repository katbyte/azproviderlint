package azt025

import "fmt"

type thing struct{}

// want +8 `"pub1@email.com" is an address at a domain someone owns: use example.com, which is kept for examples`
// want +8 `"acctest%d@test.com" is an address at a domain someone owns`
// want +8 `"a@xyz.com" is an address at a domain someone owns`
// want +10 `"First.Last\+tag@Mail.Contoso.co.uk" is an address at a domain someone owns`
func (thing) owned(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name            = "acctest-%d"
  publisher_email = "pub1@email.com"
  filled          = "acctest%d@test.com"
  emails          = ["a@xyz.com", "b@example.com"]

  contact {
    email = "First.Last+tag@Mail.Contoso.co.uk"
  }
}
`, n, n)
}

// a Go string written with escapes is reported, and left for a person to change
func (thing) escaped() string {
	return "resource \"azurerm_thing\" \"test\" {\n  email = \"a@email.com\"\n}\n" // want `"a@email.com" is an address at a domain someone owns`
}

// the domains kept for examples, an address inside something longer, and a domain filled in at run time
func (thing) fine(n int, domain string) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name       = "acctest-%d"
  first      = "a@example.com"
  second     = "a@example.org"
  third      = "a@mail.example.net"
  fourth     = "a@thing.test"
  fifth      = "a@thing.invalid"
  upper      = "a@EXAMPLE.COM"
  filled     = "admin@%s"
  joined     = "a@email.com,b@email.com"
  connection = "Server=tcp:thing;User ID=admin@thing.database.windows.net;"
  url        = "https://user@github.com/org/repo"
  spaced     = "mail a@email.com"
  not_one    = "@email.com"
}
`, n, domain)
}

func (thing) ignored(n int) string {
	//azignore:AZT025 - the tenant's own domain, which the service checks
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name  = "acctest-%d"
  owner = "admin@contoso.onmicrosoft.com"
}
`, n)
}
