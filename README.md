# opinionated-go-formatter

`ogofmt` is a Go formatter for the command line and VS Code. It uses Go's standard
`go/format` package for the basics and adds the rules below.

[Install the VS Code extension][marketplace] · [Install the CLI](#cli-installation)

[marketplace]: https://marketplace.visualstudio.com/items?itemName=misabjj.opinionated-go-formatter

## What the formatter handles

| Go code | Default formatting |
| --- | --- |
| Long lines | Wraps calls, signatures, type parameters, conditions, assignments, return values, and lists at `maxWidth` where possible. The default is 80 columns. |
| Indentation | Uses Go tabs by default. Set `indentSize` to 2 or 4 to use spaces. |
| Control flow | Adds a blank line before and after `if`, `for`, `for range`, `switch`, `select`, and standalone blocks when another statement is adjacent. Keeps `else` attached. |
| Block boundaries | Removes blank lines just inside opening and closing braces of statement blocks and after the opening brace of a composite literal. |
| Error checks and returns | Adds a blank line before `if err != nil` and `return` when they follow another statement. Error spacing is [configurable](#error-checks). |
| Switches and selects | Indents `case` and `default` inside switches. Separates clauses in both switches and selects, even for one-line assignments. Keeps the first statement directly below its label. |
| Structs and maps | Puts each keyed struct field or map entry on its own line, aligns adjacent values, and adds a trailing comma. Even a single entry expands inside a call. |
| Assignments | Adds a blank line after assigning a multiline composite literal, including a pointer such as `&Ticket{...}`. |
| Functions and methods | Expands nonempty one-line bodies and separates consecutive declarations with a blank line. |
| Function calls | Removes blank lines between arguments unless a comment separates them. |
| Anonymous functions | Expands nonempty one-line function literals. Separates callback assignments and calls that take callbacks from nearby statements. |
| Method chains | Breaks chains of three or more calls after each dot. Two-call chains wrap when too long. Counts calls inside arguments separately. |
| Strings and comments | Can split long double-quoted arguments and field values at spaces using `+`. Leaves raw string contents intact and does not wrap comment text. |

[See examples](#formatting) · [Set up VS Code](#vs-code) ·
[Run the CLI](#usage) · [Configure a project](#project-configuration) ·
[Exclude files](#ignore-files-and-folders)

## VS Code

Install **Opinionated Go Formatter** from the [VS Code Marketplace][marketplace].
Open a Go file and select
**Format Document With…** → **Configure Default Formatter…** →
**Opinionated Go Formatter**.

The extension includes the formatter. See the [extension guide](vscode/README.md)
for format on save and workspace settings.

For manual installation, download the VSIX for your platform from
[GitHub Releases](https://github.com/misabjj/opinionated-go-formatter/releases/latest)
and run **Extensions: Install from VSIX…** in VS Code. For Apple silicon,
choose `darwin-arm64`.

## CLI installation

Install `ogofmt` for your user account with Go 1.27 or newer. The standalone
CLI runs without VS Code, Node.js, or an external `gofmt` command.

```sh
go install github.com/misabjj/opinionated-go-formatter/cmd/ogofmt@latest
ogofmt --version
```

To run `ogofmt` from any project, add the directory printed by `go env GOBIN`
to your `PATH`. If it prints nothing, use `$(go env GOPATH)/bin`. For example,
add this line to `~/.zshrc` or `~/.bashrc` when using the default install path.

```sh
export PATH="$(go env GOPATH)/bin:$PATH"
```

If you’re upgrading from v0.7.0 or earlier, replace `opinionated-go-formatter`
with `ogofmt` in your scripts. Keep your existing `ogfmt.json`.

## Usage

```sh
# Preview a file
ogofmt main.go

# Format a directory in place
ogofmt -w ./internal

# List files that need formatting
ogofmt --check .

# Read from stdin and write to stdout
ogofmt < main.go
```

With `--check`, exit status 0 means the files are formatted and 1 means at
least one file would change. Errors return 2. The `-w` flag replaces each
changed file atomically. Directory scans skip hidden files, ignored paths,
`vendor`, `node_modules`, and `target`. Up to four workers format files in
parallel, with output kept in traversal order.

## Project configuration

From your project root, run

```sh
ogofmt init
```

In VS Code, run **Opinionated Go Formatter: Initialize Configuration** from
the Command Palette. Both commands create `ogfmt.json` and leave any existing
file untouched.

```json
{
  "maxWidth": 80,
  "indentSize": 4,
  "ignore": []
}
```

- `maxWidth` accepts a positive integer. The default is 80 columns.
- `indentSize` accepts 2 or 4 spaces per level. The initializer chooses 4.
  Without an explicit setting, the formatter keeps Go tabs and counts them
  at four-column stops.
- `ignore` lists paths to skip. An empty array adds no exclusions.

The CLI and VS Code read these settings on the next format. A nested
`ogfmt.json` inherits omitted settings and adds its own ignore patterns.
For example, `{"maxWidth": 100, "indentSize": 2}` wraps at 100 columns
and indents with two spaces.

## Ignore files and folders

Create `ogfmt.json` in your project root. For example, this skips the
top-level `tools` folder, every `generated` folder, and Go protobuf files.

```json
{
  "ignore": ["/tools/", "generated/", "*.pb.go"]
}
```

Patterns use the same matcher as `.gitignore`. A leading slash anchors the
pattern to the folder containing the config. Nested configs add exclusions.
When you pass a path, the formatter looks for configs from that path up to
the nearest Git root or filesystem root.

Ignored paths are skipped during previews, `--check`, and `-w`, even when
you name a file directly. Directory scans also honor `.gitignore` and
`.ignore`.

For stdin, the formatter checks the working directory. Editors can pass
`--stdin-filepath path/to/file.go` to apply filename patterns too. Ignored
stdin is returned unchanged.

## Formatting

The configured width is a soft limit. Comments, raw strings, and expressions
without a safe place to break can exceed it. Running `gofmt` afterward can
undo some of these formatting choices.

### Error checks

Before

```go
package users

func lookup(id int) (*User, error) {
	name, err := fetchName(id)
	if err != nil {
		return nil, err
	}
	user := &User{ID: id, Name: name}
	return user, nil
}
```

After

```go
package users

func lookup(id int) (*User, error) {
	name, err := fetchName(id)

	if err != nil {
		return nil, err
	}

	user := &User{
		ID:   id,
		Name: name,
	}

	return user, nil
}
```

Use `--error-gap` in the CLI or `opinionatedGoFormatter.errorGap` in VS Code
for checks that assign `err` in the preceding statement or in the `if` itself.
Choose `blank` (default) to insert a blank line, `compact` to remove it, or
`preserve` to keep the existing spacing.

### Switch cases

Short cases get the same spacing as longer ones. A leading `for` or `return`
stays directly below the `case` or `default` label.

```go
switch node := node.(type) {
	case *ast.SwitchStmt:
		body = node.Body

	case *ast.TypeSwitchStmt:
		body = node.Body

	case *ast.BlockStmt:
		for _, statement := range node.List {
			inspect(statement)
		}

	default:
		return
}
```

### Method chains and maps

The outer chain gets a blank line on each side. The nested call
`session.As(user)` stays on one line. The map expands even with one entry.

```go
user := createUser()

client.
	Resource("cats").
	Store(session.As(user).Client, map[string]any{
		"name": "Miso",
	}).
	AssertOK()

checkDatabase()
```

For named types such as `db.Values`, the formatter expands literals when
every key is an identifier or a string literal. The same rule applies when
a slice, array, or map supplies the element type. Empty literals such as
`db.Values{}` stay compact.

```go
var All = []laravel.Seeder{
	{
		Name:          "database",
		Run:           database,
		WithoutEvents: true,
	},
}
```

## Development

```sh
go test -race ./...
go vet ./...
go build ./cmd/ogofmt
```

### Build the extension

Use Node.js 22+ and Go 1.27+. From the repository root, run

```sh
cd vscode
npm ci --ignore-scripts
npm test
npm run package
```

Install the resulting file from `vscode/dist`. To target a specific platform,
run `npm run package -- linux-x64`, substituting the desired VS Code target.

### Publish a version

Keep the versions in `internal/cli/main.go`, `vscode/package.json` and the lockfile in sync.
Publish a stable GitHub release with a matching tag such as `v0.5.2`.
The [release workflow](.github/workflows/publish.yml) tests the CLI and
extension, builds nine VSIX packages and submits them to the Marketplace.
Re-running the workflow skips packages that were already published.

Use **Actions → Publish VS Code extension → Run workflow** to test the build
without publishing. Drafts and pre-releases are excluded from publication.

The Marketplace [Trusted Publishing](https://code.visualstudio.com/api/working-with-extensions/publishing-extension#_publish-with-github-actions-and-trusted-publishing)
policy binds `misabjj/opinionated-go-formatter`, workflow `publish.yml` and
GitHub environment `marketplace`. Only the publishing job requests an OIDC
token. The environment accepts release tags matching `v*`.

## License

[MIT](LICENSE)
