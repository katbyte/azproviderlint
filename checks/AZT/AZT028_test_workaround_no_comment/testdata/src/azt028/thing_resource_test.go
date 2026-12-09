package azt028

import "fmt"

type thing struct{}

// want +9 `prevent_deletion_if_contains_resources = false has no comment saying why it is needed: add one on the line above, so the next reader knows when it can go`
// want +13 `time_sleep has no comment saying why it is needed`
// want +17 `provisioner "local-exec" has no comment saying why it is needed`
// want +25 `ignore_changes has no comment saying why it is needed`
func (thing) bare(n int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = false
    }
  }
}

resource "time_sleep" "wait" {
  create_duration = "5m"
}

resource "null_resource" "run" {
  provisioner "local-exec" {
    command = "az thing fix"
  }
}

resource "azurerm_thing" "test" {
  name = "acctest-%d" # the name

  lifecycle {
    ignore_changes = [tags]
  }
}
`, n)
}

func (thing) explained(n int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      # the service puts an alert rule in the group, which the test did not make
      prevent_deletion_if_contains_resources = false
    }
  }
}

// the role assignment takes a few minutes to reach the data plane
resource "time_sleep" "wait" {
  create_duration = "5m"
}

resource "null_resource" "run" {
  /* the provider cannot
     do this yet */
  provisioner "local-exec" {
    command = "az thing fix"
  }
}

resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    ignore_changes = [tags] # the service adds a tag of its own
  }
}

resource "azurerm_thing" "above" {
  name = "acctest-%d"

  # the service adds a tag of its own
  lifecycle {
    ignore_changes = [tags]
  }
}
`, n, n)
}

func (thing) template(n int) string {
	return fmt.Sprintf(`
resource "azurerm_resource_group" "test" {
  name = "acctestRG-%d"
}
`, n)
}

// a placeholder on the line above is not a comment, and nor is a blank line between the two
// want +5 `time_sleep has no comment saying why it is needed`
// want +10 `time_sleep has no comment saying why it is needed`
func (r thing) notExplained(n int) string {
	return fmt.Sprintf(`
%s
resource "time_sleep" "wait" {
  create_duration = "5m"
}

# waits for the thing

resource "time_sleep" "other" {
  create_duration = "5m"
}
`, r.template(n))
}

// nothing here works around anything
func (thing) fine(n int) string {
	return fmt.Sprintf(`
provider "azurerm" {
  features {
    resource_group {
      prevent_deletion_if_contains_resources = true
    }
  }
}

resource "null_resource" "plain" {}

resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    create_before_destroy = true
  }
}
`, n)
}

func (thing) ignored() string {
	//azignore:AZT028 - explained in the test that uses it
	return `
resource "time_sleep" "wait" {
  create_duration = "5m"
}
`
}
