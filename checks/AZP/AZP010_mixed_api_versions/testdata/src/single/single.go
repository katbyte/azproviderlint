package single

// one version of each API, however many APIs
import (
	_ "sdk/resource-manager/compute/2024-03-02/virtualmachines"
	_ "sdk/resource-manager/network/2025-07-01/bastionhosts"
	_ "sdk/resource-manager/network/2025-07-01/subnets"
	_ "sdk/resource-manager/storage/2023-05-01/accounts"
)
