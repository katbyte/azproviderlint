# AZS038 - a description must not be set with both Description and MarkdownDescription

AZS038 reports a description set with both `Description` and `MarkdownDescription`. Two copies of every description drift apart.

## Flagged Code

```go
"name": schema.StringAttribute{
	Description:         "The name of the Thing.",
	MarkdownDescription: "The name of the Thing.",
},
```

```text
both Description and MarkdownDescription are set - keep one
```

## Passing Code

```go
"name": schema.StringAttribute{
	Description: "The name of the Thing.",
},
```

## What is checked

Framework schemas, attributes and blocks, and provider functions and their parameters. The plugin SDK has only `Description`, so it is never reported. Test files and state migrations are skipped.

To choose which of the two fields is used, set `use` on [AZS010](../AZS010_description_missing).

## Options

| Option | Default | Effect |
|---|---|---|
| `places` | everywhere | where to look, as one place or a list of them, out of those [AZS010](../AZS010_description_missing#options) lists |

```yaml
          AZS038:
            places: [resources, properties]
```

```bash
azproviderlint -AZS038.places=resources -AZS038.places=properties ./...
```

See the [root README](../../../README.md#options) for where the settings go.

## Ignoring Reports

Put `//azignore:AZS038 - <reason>` at the end of the reported line, or on the line above it. The reason is required.

```go
MarkdownDescription: "The `name` of the Thing.", //azignore:AZS038 - <reason>
```

Under golangci-lint, `//nolint:azproviderlint` in the same place also works, but it silences every azproviderlint check on that line.
