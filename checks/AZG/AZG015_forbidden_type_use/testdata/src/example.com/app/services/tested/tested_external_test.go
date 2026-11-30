package tested_test

import "example.com/app/legacy"

var _ = legacy.Thing{}.Name // want `legacy.Thing must not be used here$`
