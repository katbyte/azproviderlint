package azr017

import (
	"context"
	"testing"

	"azr017/things"
)

// a test tidying up after itself has nothing waiting on the result
func TestSweep(t *testing.T) {
	_, _ = things.Client{}.CreateOrUpdate(context.Background(), "", nil)
}
