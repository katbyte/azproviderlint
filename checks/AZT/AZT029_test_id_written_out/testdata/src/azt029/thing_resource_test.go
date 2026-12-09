package azt029

import "fmt"

type thing struct{}

// want +10 `tenant_id is a tenant ID written out: take it from data.azurerm_client_config, or use the all-zero ID where any will do`
// want +10 `subscription_id is a subscription ID written out`
// want +10 `partner_tenant_id is a tenant ID written out`
// want +10 `a subscription ID is written out in a resource ID: take it from data.azurerm_client_config, or use the all-zero ID where any will do`
// want +12 `target_subscription_id is a subscription ID written out`
// want +12 `a subscription ID is written out in a resource ID`
func (thing) writtenOut(n int) string {
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name              = "acctest-%d"
  tenant_id         = "72f988bf-86f1-41af-91ab-2d7cd011db47"
  subscription_id   = "12345678-1234-1234-1234-123456789ABC"
  partner_tenant_id = "72f988bf-86f1-41af-91ab-2d7cd011db47"
  scope             = "/subscriptions/12345678-1234-1234-1234-123456789abc/resourceGroups/acctestRG-%d"

  identity {
    target_subscription_id = "12345678-1234-1234-1234-123456789abc"
    scopes                 = ["/Subscriptions/12345678-1234-1234-1234-123456789abc"]
  }
}
`, n, n)
}

// the ID that is nobody's, an ID that is filled in or worked out, and IDs of other kinds
func (thing) fine(n int, tenant string) string {
	return fmt.Sprintf(`
data "azurerm_client_config" "current" {}

resource "azurerm_thing" "test" {
  name              = "acctest-%d"
  tenant_id         = data.azurerm_client_config.current.tenant_id
  subscription_id   = "00000000-0000-0000-0000-000000000000"
  partner_tenant_id = "%s"
  other_tenant_id   = %q
  client_id         = "72f988bf-86f1-41af-91ab-2d7cd011db47"
  object_id         = "72f988bf-86f1-41af-91ab-2d7cd011db47"
  tenant_ids        = ["72f988bf-86f1-41af-91ab-2d7cd011db47"]
  tenant_id_name    = "72f988bf-86f1-41af-91ab-2d7cd011db47"
  scope             = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/acctestRG-%d"
  filled_scope      = "/subscriptions/%s/resourceGroups/acctestRG-%d"
  worked_out        = "/subscriptions/${data.azurerm_client_config.current.subscription_id}/resourceGroups/group"
  not_an_id         = "/subscriptions/mine"
}
`, n, tenant, tenant, n, tenant, n)
}

func (thing) ignored(n int) string {
	//azignore:AZT029 - Microsoft's own tenant, which the service looks for
	return fmt.Sprintf(`
resource "azurerm_thing" "test" {
  name      = "acctest-%d"
  tenant_id = "72f988bf-86f1-41af-91ab-2d7cd011db47"
}
`, n)
}
