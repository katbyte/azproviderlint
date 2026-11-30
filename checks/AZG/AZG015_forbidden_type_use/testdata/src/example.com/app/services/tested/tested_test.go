package tested

import "example.com/app/legacy"

// this rule has tests checked too
func use(t legacy.Thing) { // want `legacy.Thing must not be used here$`
	t.Do() // want `legacy.Thing must not be used here$`
}
