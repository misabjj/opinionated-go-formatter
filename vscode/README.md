# Opinionated Go Formatter

Format Go files on save with configurable line wrapping, indented switch cases,
aligned fields, and a blank line before error checks. The formatter runs
locally. Each platform package includes its own executable.

[See all formatting rules and examples](https://github.com/misabjj/opinionated-go-formatter#what-the-formatter-handles)

## Get started

Open a Go file and select **Format Document With…** → **Configure Default
Formatter…** → **Opinionated Go Formatter**. To enable it in a single
project, merge these settings into `.vscode/settings.json`.

```json
{
  "[go]": {
    "editor.defaultFormatter": "misabjj.opinionated-go-formatter",
    "editor.formatOnSave": true
  }
}
```

You can keep the Go extension installed for navigation, debugging and tests.
Use a trusted workspace. Formatting edits stay in the editor until you save.

## Example

```go
func register(name string) (*Cat, error) {
	cat := &Cat{
		Name:  name,
		Breed: "Siamese",
	}

	if err := save(cat); err != nil {
		return nil, err
	}

	return cat, nil
}
```

Set `opinionatedGoFormatter.errorGap` to `blank` (default), `compact`, or
`preserve`. Wrapping counts four columns per tab. Raw strings, comments
and expressions without a safe break can exceed the width.

## Project configuration

Run **Opinionated Go Formatter: Initialize Configuration** from the Command
Palette to create and open `ogfmt.json` in your workspace folder. The command
leaves an existing file untouched. You can also run
`ogofmt init` from the [standalone CLI](https://github.com/misabjj/opinionated-go-formatter#cli-installation).

The initializer sets `maxWidth` to 80 and `indentSize` to 4. Set `maxWidth`
to any positive integer and `indentSize` to 2 or 4 spaces. Omitted settings
inherit from parent folders. Without an indentation setting, Go tabs remain
the default.

The extension offers JSON completion and reads changes on the next format.

```json
{
  "maxWidth": 100,
  "indentSize": 2,
  "ignore": ["/database/migrations/", "/tools/", "generated/", "*.pb.go"]
}
```

A leading slash anchors a pattern to the configuration folder. Nested
configs can add exclusions. An ignored document receives no formatting edits.

[Source and CLI](https://github.com/misabjj/opinionated-go-formatter) ·
[Report a problem](https://github.com/misabjj/opinionated-go-formatter/issues)
