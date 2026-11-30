package alias

import "example.com/app/clients"

type mine = clients.Client // want `clients.Client must not be used here: use the lookups$`

func stop(m *mine) {
	m.Stop() // want `clients.Client must not be used here: use the lookups$`
}
