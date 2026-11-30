package b

import "example.com/withtests/light/a"

// only the tests of a import the banned package, which still says nothing about its own code
var _ = a.Shared
