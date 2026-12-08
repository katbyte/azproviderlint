package azt030

import "fmt"

type thing struct{}

func (r thing) template(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, r.basic(n), n) // want `template calls basic, which leads back to template, for ever: any test that uses it crashes when it is run`
}

func (r thing) basic(n int) string {
	return fmt.Sprintf(`
%s

resource "azurerm_thing" "test" {
  name = "acctest-%d"
}
`, r.template(n), n)
}

// a loop of three is reported once, in the first of them
func first(n int) string {
	return second(n) + "a" // want `first calls second, which leads back to first, for ever`
}

func second(n int) string {
	text := third(n)

	return text
}

func third(n int) string {
	return first(n)
}

// reaches a loop without being part of one
func outside(n int) string {
	return first(n)
}

// each of these can stop: one decides whether to call, and one calls itself, which is staticcheck's to report
func counts(n int) string {
	if n == 0 {
		return ""
	}

	return countsBack(n - 1)
}

func countsBack(n int) string {
	return counts(n)
}

func itself(n int) string {
	return itself(n)
}

// a function that does not return a string is not one a config is built with
func ping(n int) int {
	return pong(n)
}

func pong(n int) int {
	return ping(n)
}

// nothing loops here
func (r thing) plain(n int) string {
	return fmt.Sprintf("%s %d", r.leaf(n), n)
}

func (thing) leaf(n int) string {
	return fmt.Sprintf("%d", n)
}
