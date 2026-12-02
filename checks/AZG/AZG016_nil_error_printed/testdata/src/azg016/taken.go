package azg016

import "fmt"

// the name errors is taken, so the fix leaves fmt.Errorf alone
func taken() error {
	var errors []string

	m, err := find("a")
	if err != nil || m == nil {
		return fmt.Errorf("finding it: %+v (%d before)", err, len(errors)) // want `err can be nil here`
	}

	if m.Properties == nil {
		return fmt.Errorf("finding it: %+v", err) // want `err can be nil here`
	}

	return nil
}
