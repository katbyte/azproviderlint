package azg016

import (
	"fmt"
	"log"
)

// errors is not imported here, so the fix adds it
func unimported() error {
	m, err := find("a")
	if err != nil || m == nil {
		return fmt.Errorf("finding it: %+v", err) // want `err can be nil here`
	}

	log.Print(m)

	m, err = find("b")
	if err != nil || m == nil {
		return fmt.Errorf("finding the other: %+v", err) // want `err can be nil here`
	}

	return nil
}
