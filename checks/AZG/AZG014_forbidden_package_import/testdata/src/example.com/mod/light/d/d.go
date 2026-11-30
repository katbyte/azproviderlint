package d

import "example.com/mod/light/plain/fixtures" // want `example.com/mod/light/plain/fixtures is for tests only, and this is not a test file$`

// shared test code is for tests whether or not it reaches the banned package
var _ = fixtures.Shared
