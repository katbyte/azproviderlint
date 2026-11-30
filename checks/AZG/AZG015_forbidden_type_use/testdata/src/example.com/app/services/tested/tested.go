package tested

import "example.com/app/legacy"

var _ legacy.Thing // want `legacy.Thing must not be used here$`
