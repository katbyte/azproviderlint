package azt014

import (
	"fmt"
	"testing"

	"azt014/acceptance"
)

type StorageQueueResource struct{}

func TestAccStorageQueue_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "azurerm_storage_queue", "test")
	r := StorageQueueResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{{Config: r.basic(data)}, {Config: r.early(data)}, {Config: r.requiresImport(data)}})
}

func (r StorageQueueResource) basic(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_account" "test" {
  name = "acctest%d"
}

resource "azurerm_storage_queue" "test" {
  name               = "acctestqueue-%d"
  storage_account_id = azurerm_storage_account.test.id
}
`, r.template(data), data.RandomInteger, data.RandomInteger)
}

func (r StorageQueueResource) early(data acceptance.TestData) string {
	// want +1 `azurerm_storage_queue\.test is what this test is for - put it last in the config, after data\.azurerm_storage_account\.read`
	return fmt.Sprintf(`
%s

resource "azurerm_storage_queue" "test" {
  name = "acctestqueue-%d"
}

resource "azurerm_storage_account" "extra" {
  name = "acctest%d"
}

data "azurerm_storage_account" "read" {
  name = azurerm_storage_account.extra.name
}
`, r.template(data), data.RandomInteger, data.RandomInteger)
}

// another of the same kind, under another label, is not the one the test is for
func (r StorageQueueResource) requiresImport(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_queue" "import" {
  name = azurerm_storage_queue.test.name
}
`, r.basic(data))
}

func (r StorageQueueResource) second(data acceptance.TestData) string {
	return fmt.Sprintf(`
%s

resource "azurerm_storage_queue" "other" {
  name = "acctestqueue-other"
}

resource "azurerm_storage_queue" "test" {
  name = "acctestqueue-%d"
}
`, r.template(data), data.RandomInteger)
}

// a config with nothing the test is for in it, and one with nothing else in it
func (StorageQueueResource) template(data acceptance.TestData) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}

resource "azurerm_virtual_network" "test" {
  name = "acctestvn-%d"
}
`, data.RandomInteger, data.RandomInteger)
}

func (StorageQueueResource) alone() string {
	return `
resource "azurerm_storage_queue" "test" {
  name = "acctestqueue"
}
`
}

type StorageQueueDataSource struct{}

func TestAccStorageQueueDataSource_basic(t *testing.T) {
	data := acceptance.BuildTestData(t, "data.azurerm_storage_queue", "test")

	data.DataSourceTest(t, []acceptance.TestStep{{Config: StorageQueueDataSource{}.basic()}, {Config: StorageQueueDataSource{}.early()}})
}

// each of the two is last in the configs of its own test, and the file's tests are read together
func (StorageQueueDataSource) basic() string {
	return `
resource "azurerm_storage_queue" "test" {
  name = "acctestqueue"
}

data "azurerm_storage_queue" "test" {
  name = azurerm_storage_queue.test.name
}
`
}

func (StorageQueueDataSource) early() string {
	// want +1 `data\.azurerm_storage_queue\.test is what this test is for - put it last in the config, after azurerm_storage_account\.extra`
	return `
data "azurerm_storage_queue" "test" {
  name = "acctestqueue"
}

resource "azurerm_storage_account" "extra" {
  name = "acctest"
}
`
}
