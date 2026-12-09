# AZT028 - a workaround in a test's Terraform must have a comment saying why

AZT028 reports a workaround in a test's Terraform that has no comment beside it.

A sleep, a shell command or an `ignore_changes` hides something the service or the provider gets wrong. Without the reason nobody can tell whether it is still needed, so it is copied into the next test and never taken out.

## Flagged Code

```hcl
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

resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    ignore_changes = [tags]
  }
}
```

## Passing Code

```hcl
# the role assignment takes a few minutes to reach the data plane
resource "time_sleep" "wait" {
  create_duration = "5m"
}

resource "azurerm_thing" "test" {
  name = "acctest-%d"

  lifecycle {
    ignore_changes = [tags] # the service adds a tag of its own
  }
}
```

## What is looked at

Every string in a `_test.go` file that holds Terraform and parses. Four things need a comment:

- `resource "time_sleep"`
- a `provisioner` block, such as `local-exec`
- `ignore_changes` in a `lifecycle` block
- `prevent_deletion_if_contains_resources = false`

The comment goes on the same line, or alone on the line above. For `ignore_changes` it may also go above the `lifecycle` block. What it says is not read.

Not reported:

- `null_resource` and `terraform_data` on their own: the `provisioner` inside is what is reported
- a comment in the Go, which does not travel with the Terraform when it is copied

## No fix

AZT028 only reports. Say what the workaround is for, or take it out.

## Ignoring Reports

No comment can go inside a string that runs over several lines, so put `//azignore:AZT028 - <reason>` on the line above the one the string starts on. It covers the whole string. The reason is required.

```go
	//azignore:AZT028 - <reason>
	return fmt.Sprintf(`
resource "time_sleep" "wait" {
  create_duration = "5m"
}
`, data.RandomInteger)
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
