# AZS035 - a property named for a password or secret must be sensitive

AZS035 reports a text property named for a password or secret that is not marked `Sensitive`.

A value that is not sensitive is printed in every plan, and so in the logs of whatever runs Terraform.

## Flagged Code

```go
"admin_password": {
	Type:     pluginsdk.TypeString,
	Required: true,
},
```

```text
"admin_password" is named for a secret but is not sensitive - set Sensitive: true
```

## Passing Code

```go
"admin_password": {
	Type:      pluginsdk.TypeString,
	Required:  true,
	Sensitive: true,
},
```

## What is checked

A plugin SDK property of `TypeString`, or a framework `StringAttribute`, whose name ends in the word `password` or `secret`: `password`, `admin_password`, `client_secret`. It is checked whether the user sets it or it is only read back.

Not reported:

- a name that only mentions one, such as `secret_id` or `password_expiration`
- a flag or a block named for one, which holds no secret itself
- a write-only property, which is never kept
- anything in a package named `migration` or `migrations`

## Options

| Option | Default | Effect |
|---|---|---|
| `name` | `(^\|_)(password\|secret)$` | regular expressions; a property is checked when its name matches any of them |

`name` takes several values: a list in the golangci settings, or the flag repeated on the command line.

```yaml
          AZS035:
            name:
              - '(^|_)(password|secret)$'
              - '(^|_)(access_key|sas_token|connection_string)$'
```

```bash
azproviderlint -AZS035 '-AZS035.name=(^|_)(password|secret)$' '-AZS035.name=(^|_)(access_key|sas_token|connection_string)$' ./...
```

Once one is set the built-in name is no longer checked, unless a pattern has it.

See the [root README](../../../README.md#options) for where the settings go.

## Fix

None is offered.

## Ignoring Reports

Put `//azignore:AZS035 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.

## Reference

- azurerm contributor guide: [Schema Design Considerations: Validation](https://github.com/hashicorp/terraform-provider-azurerm/blob/main/contributing/topics/schema-design-considerations.md#validation)
- Terraform plugin docs: [Sensitive state best practices: Using Sensitive Flag functionality](https://developer.hashicorp.com/terraform/plugin/best-practices/sensitive-state#using-sensitive-flag-functionality)
