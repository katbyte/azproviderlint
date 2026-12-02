package azg016

import (
	"errors"
	"fmt"
	"log"
	"testing"
)

type response struct {
	Model        *model
	HttpResponse *int
}

type model struct {
	Properties *properties
	Name       string
	Tags       []string
}

type properties struct {
	HSMUri *string
}

func get(id string) (response, error) { return response{}, nil }

func find(id string) (*model, error) { return nil, nil }

func notFound(r *int) bool { return r == nil }

func gone(id string) error { return nil }

// one check for two problems
func combined(id string) error {
	resp, err := get(id)
	if err != nil || resp.Model == nil {
		return fmt.Errorf("retrieving %s: %+v", id, err) // want `err can be nil here, so the message would end in <nil>`
	}

	return nil
}

// several things missing stay in one check
func several(id string) error {
	resp, err := get(id)
	if err != nil || resp.Model == nil || resp.Model.Properties == nil || resp.Model.Properties.HSMUri == nil {
		return fmt.Errorf("retrieving %s: %w", id, err) // want `err can be nil here`
	}

	return nil
}

// the value only lives inside the if, so the second half is an else if
func scoped(id string) error {
	if resp, err := get(id); err != nil || resp.Model == nil {
		return fmt.Errorf("retrieving %s: %+v", id, err) // want `err can be nil here`
	}

	return nil
}

// everything else in the body goes on both halves
func notFoundFirst(id string) error {
	resp, err := get(id)
	if err != nil || resp.Model == nil {
		if notFound(resp.HttpResponse) {
			return gone(id)
		}

		// it is there but could not be read
		return fmt.Errorf("retrieving %s: %+v", id, err) // want `err can be nil here`
	}

	return nil
}

// empty as well as nil, and an else to keep
func emptyWithElse(id string) (string, error) {
	m, err := find(id)
	name := ""
	if err != nil || m == nil || m.Name == "" || len(m.Tags) == 0 {
		return "", fmt.Errorf("finding %s: %+v", id, err) // want `err can be nil here`
	} else {
		name = m.Name
	}

	return name, nil
}

// nil and empty are both checked for the one value
func nilOrEmpty(id string) error {
	resp, err := get(id)
	if err != nil || resp.Model.Properties.HSMUri == nil || *resp.Model.Properties.HSMUri == "" {
		return fmt.Errorf("retrieving %s: %+v", id, err) // want `err can be nil here`
	}

	return nil
}

// nothing left to format
func plain() error {
	m, err := find("a")
	if err != nil || m == nil {
		return fmt.Errorf("finding 100%% of it: %+v", err) // want `err can be nil here`
	}

	return nil
}

// the body carries on, so the second half must not run after the first
func carriesOn(id string) {
	m, err := find(id)
	if err != nil || m == nil {
		log.Printf("[DEBUG] finding %s: %+v", id, err) // want `err can be nil here`
	}

	for _, id := range []string{"a"} {
		m, err := find(id)
		if err != nil || m == nil {
			log.Printf("[DEBUG] finding %s: %+v", id, err) // want `err can be nil here`
			continue
		}
	}
}

// calling Error on it would crash, and both messages are reworded by the one fix
func crashes(id string) error {
	m, err := find(id)
	if err != nil || m == nil {
		log.Printf("[DEBUG] finding %s: %s", id, err.Error()) // want `err can be nil here, and calling Error on it would crash`
		return fmt.Errorf("finding %s: %+v", id, err)         // want `err can be nil here, so the message would end in <nil>`
	}

	return nil
}

// already returned above, then printed under a later check
func checkedAbove(id string) error {
	resp, err := get(id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if resp.Model == nil {
		return fmt.Errorf("retrieving %s: %+v", id, err) // want `err can be nil here`
	}

	if resp.Model.Properties == nil {
		return fmt.Errorf("retrieving: %+v", err) // want `err can be nil here`
	}

	return nil
}

// checked one error and printed another
func wrongError(id string) error {
	resp, err := get(id)
	if err != nil {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	_, findErr := find(*resp.Model.Properties.HSMUri)
	if findErr != nil {
		return fmt.Errorf("finding %s: %+v", id, err) // want `err can be nil here`
	}

	return nil
}

// reported, but what to say in its place is not something the fix can know
func noFix(id string, known map[string]string, t *testing.T) error {
	m, err := find(id)
	_, ok := known[id]
	if err != nil || !ok {
		return fmt.Errorf("finding %s: %+v", id, err) // want `err can be nil here`
	}

	if err != nil || m == nil {
		return fmt.Errorf("finding %s: %+v (try again)", id, err) // want `err can be nil here`
	}

	if err != nil || m.Properties == nil {
		return fmt.Errorf(`finding %s: %+v`, id, err) // want `err can be nil here`
	}

	if err != nil || m.Name == "" {
		return errors.New(fmt.Sprint("finding: ", err)) // want `err can be nil here`
	}

	return fmt.Errorf("finding %s: %+v", id, err) // want `err can be nil here`
}

// not reported: err is an error wherever it is printed
func fine(id string, t *testing.T) error {
	if m, err := find(id); err == nil {
		log.Print(m)
	} else {
		return fmt.Errorf("finding %s: %+v", id, err)
	}

	resp, err := get(id)
	if err != nil && !notFound(resp.HttpResponse) {
		return fmt.Errorf("retrieving %s: %+v", id, err)
	}

	if err != nil || resp.Model == nil {
		if err != nil {
			return fmt.Errorf("retrieving %s: %+v", id, err)
		}

		return fmt.Errorf("retrieving %s: `model` was nil", id)
	}

	if err == nil {
		_, err = find(id)
		log.Printf("[DEBUG] finding %s: %+v", id, err)
	}

	for range 3 {
		if _, err = find(id); err == nil {
			break
		}

		log.Printf("[DEBUG] finding %s: %+v", id, err)
	}

	switch {
	case err != nil:
		return fmt.Errorf("finding %s: %+v", id, err)
	case resp.Model == nil:
		return errors.New("`model` was nil")
	}

	// under a check for nil, the nil is meant
	if _, err = find(id); err == nil || err.Error() != "not found" {
		t.Errorf("expected not found, got %+v", err)
	}

	_, err = find(id)
	if err == nil {
		t.Fatal("expected an error")
	}
	t.Logf("got %+v", err)

	_, err = find(id)
	if err == nil {
		panic("expected an error")
	}
	log.Printf("got %+v", err)

	_, err = find(id)
	if err == nil {
		return nil
	}

	return fmt.Errorf("finding %s: %+v", id, err)
}

// not reported: a function inside changes the error, so the check says little about it later
func changedInside(id string) error {
	var err error
	retry := func() { _, err = find(id) }

	if err == nil {
		retry()
		return fmt.Errorf("finding %s: %+v", id, err)
	}

	return nil
}
