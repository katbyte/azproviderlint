package tested

import "example.com/app/legacy"

// a test is checked unless the settings say otherwise
func use(t legacy.Thing) { // want `legacy.Thing must not be used here$`
	t.Do() // want `legacy.Thing must not be used here$`
}
