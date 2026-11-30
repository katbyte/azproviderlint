package b

import (
	"testing"

	"example.com/tagged/heavy" // want `this package must not import example\.com/tagged/heavy when built with -tags=slim`
)

func TestB(t *testing.T) { heavy.Everything() }
