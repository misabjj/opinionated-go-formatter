# opinionated-go-formatter

A Go formatter for people who prefer more space around error checks, indented
switch cases, and one field per line in keyed struct and map literals.

## Install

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

## License

[MIT](LICENSE)
