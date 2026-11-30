package b_test

import (
	"testing"

	"example.com/tagged/services/helpers" // want `this package must not reach example\.com/tagged/heavy when built with -tags=slim, and this import does: example\.com/tagged/services/helpers -> example\.com/tagged/heavy`
)

func TestHelpers(t *testing.T) { helpers.Help() }
