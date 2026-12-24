# Opinionated Go Formatter

Format Go files on save with 80-column wrapping, indented switch cases,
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

## Exclude files

Add `ogfmt.json` to the project root. The extension includes JSON completion
for this file and reads changes on the next format.

```json
{
  "ignore": ["/database/migrations/", "/tools/", "generated/", "*.pb.go"]
}
```

A leading slash anchors a pattern to the configuration folder. Nested
configs can add exclusions. An ignored document receives no formatting edits.

[Source and CLI](https://github.com/misabjj/opinionated-go-formatter) ·
[Report a problem](https://github.com/misabjj/opinionated-go-formatter/issues)
