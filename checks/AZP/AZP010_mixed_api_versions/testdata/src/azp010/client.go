package azp010

import (
	_ "sdk/resource-manager/compute/2024-03-01/disks"                // want `compute is used at API version 2024-03-01 here and 2024-03-02 elsewhere in this package - use one version`
	_ "sdk/resource-manager/compute/2024-03-02/virtualmachines"
	_ "sdk/resource-manager/network/2023-09-01/networkinterfaces"    // want `network is used at API version 2023-09-01 here and 2025-07-01 elsewhere in this package - use one version`
	_ "sdk/resource-manager/network/2023-09-01/publicipaddresses"    // want `network is used at API version 2023-09-01 here and 2025-07-01 elsewhere in this package - use one version`
	_ "sdk/resource-manager/network/2024-01-01-preview/routes"       // want `network is used at API version 2024-01-01-preview here and 2025-07-01 elsewhere in this package - use one version`
	_ "sdk/resource-manager/network/2025-07-01"
	_ "sdk/resource-manager/network/2025-07-01/bastionhosts"
	_ "sdk/resource-manager/storage/2023-05-01/accounts"
	old "track1/services/dns/mgmt/2016-04-01/dns" // want `dns is used at API version 2016-04-01 here and 2018-05-01 elsewhere in this package - use one version`
	"track1/services/dns/mgmt/2018-05-01/dns"
)

var (
	_ = old.Zone
	_ = dns.Zone
)
