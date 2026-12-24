# opinionated-go-formatter

A Go formatter for people who prefer more space around error checks, indented
switch cases, and one field per line in keyed struct and map literals.

## VS Code

Download the package for your platform from
[GitHub Releases](https://github.com/misabjj/opinionated-go-formatter/releases/latest).
For Apple silicon, choose `darwin-arm64`. In VS Code, run
**Extensions: Install from VSIX…**, open a Go file and select
**Format Document With…** → **Configure Default Formatter…** →
**Opinionated Go Formatter**.

Each package includes the formatter. See the [extension guide](vscode/README.md)
for format on save and workspace settings.

## CLI installation

Build with Go 1.27 or newer. The resulting binary uses the Go standard library
and runs without an external `gofmt` command.

```sh
go install github.com/misabjj/opinionated-go-formatter@latest
```

## Usage

```sh
# Preview a file
opinionated-go-formatter main.go

# Format a directory in place
opinionated-go-formatter -w ./internal

# List files that need formatting
opinionated-go-formatter --check .

# Read from stdin and write to stdout
opinionated-go-formatter < main.go
```

With `--check`, exit status 0 means the files are formatted and 1 means at
least one file would change. Errors return 2. The `-w` flag replaces each
changed file atomically. Directory scans skip hidden files, ignored paths,
`vendor`, `node_modules`, and `target`. Up to four workers format files in
parallel, with output kept in traversal order.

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

The formatter wraps code at 80 columns, with tab stops every four columns.
It splits long calls, signatures, expressions, and lists. Two-method chains
also break after each dot when they exceed the limit. Long double-quoted
messages can become concatenated constants with the same value.

Comments, raw strings, and code without a supported break point can still
exceed 80 columns.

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

A blank line separates `if`, `for`, `switch`, `select`, and standalone blocks
from neighboring statements on either side. An `else` stays with its `if`.
The first statement or clause stays next to the opening brace.
Switches and selects have a blank line between clauses, except for adjacent
switch cases that each contain a single one-line assignment. A blank line
still separates the last case from `default`. When a clause starts with a
`for` or `for range` loop, a blank line separates the label from the loop.

Use `--error-gap blank` (the default), `--error-gap compact`, or
`--error-gap preserve` to control spacing before error checks. The formatter
also expands nonempty inline callbacks and indents `case` and `default`
inside switches. Running `gofmt` afterward can undo some of these choices.

Chains of three or more method calls break after each dot. A blank line
separates the chain from neighboring statements. Calls inside arguments count
separately, so a short nested expression stays on one line.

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

## Development

```sh
go test -race ./...
go vet ./...
go build .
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

Keep the versions in `main.go`, `vscode/package.json` and the lockfile in sync.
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
