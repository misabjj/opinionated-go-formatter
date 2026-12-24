package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(test *testing.T, path, source string) {
	test.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		test.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		test.Fatal(err)
	}
}

func TestProjectIgnore(test *testing.T) {
	root := test.TempDir()
	test.Chdir(root)
	writeFixture(test, "ogfmt.json", `{"ignore":["/generated/", "*.pb.go"]}`)
	writeFixture(test, ".gitignore", "excluded/\n")
	writeFixture(test, ".ignore", "local/\n")
	writeFixture(test, "generated/ogfmt.json", "not valid JSON")
	writeFixture(test, "generated/deep/bad.go", "package broken\nfunc (")
	writeFixture(test, "excluded/bad.go", "package broken\nfunc (")
	writeFixture(test, "local/bad.go", "package broken\nfunc (")
	writeFixture(test, "app/model.pb.go", "package  app\n")
	writeFixture(test, "app/generated/main.go", "package  app\n")
	writeFixture(test, "app/ogfmt.json", `{"ignore":["cache/"]}`)
	writeFixture(test, "app/cache/bad.go", "package broken\nfunc (")

	var output bytes.Buffer
	status, err := run([]string{"--check", "."}, nil, &output, io.Discard)

	if status != 1 || err != nil ||
		output.String() != filepath.FromSlash("app/generated/main.go")+"\n" {
		test.Fatalf("check returned %d, %v, %q", status, err, output.String())
	}

	for _, path := range []string{
		".", "generated", "generated/deep", "generated/deep/bad.go",
		"app", "app/model.pb.go", "app/cache/bad.go",
	} {
		status, err := run([]string{"-w", path}, nil, io.Discard, io.Discard)

		if status != 0 || err != nil {
			test.Fatalf("%s returned %d, %v", path, status, err)
		}
	}

	ignored, err := os.ReadFile("app/model.pb.go")

	if err != nil || string(ignored) != "package  app\n" {
		test.Fatalf("ignored file changed, got %q, %v", ignored, err)
	}

	formatted, err := os.ReadFile("app/generated/main.go")

	if err != nil || string(formatted) != "package app\n" {
		test.Fatalf("expected formatted source, got %q, %v", formatted, err)
	}
}

func TestIgnoredEditorInput(test *testing.T) {
	root := test.TempDir()
	writeFixture(
		test,
		filepath.Join(root, "ogfmt.json"),
		`{"ignore":["generated/","*.pb.go"]}`,
	)
	writeFixture(
		test,
		filepath.Join(root, "generated", "doc.go"),
		"package generated",
	)
	test.Chdir(root)
	const source = "package  untouched\r\n"

	for _, args := range [][]string{
		{"--stdin-filepath", "model.pb.go"},
		{"--stdin-filepath", "generated/new.go"},
		nil,
	} {
		if args == nil {
			test.Chdir("generated")
		}

		var output bytes.Buffer
		status, err := run(args, strings.NewReader(source), &output, io.Discard)

		if status != 0 || err != nil || output.String() != source {
			test.Fatalf(
				"%v returned %d, %v, %q",
				args,
				status,
				err,
				output.String(),
			)
		}
	}
}

func TestInvalidProjectConfig(test *testing.T) {
	test.Chdir(test.TempDir())
	writeFixture(test, "code.go", "package  app\n")

	for _, config := range []string{
		`{"ignore": "cache"}`,
		`{"ignroe":[]}`,
		`{"ignore":`,
		`{} {}`,
		`null`,
		`{"ignore":null}`,
		`{"maxWidth":0}`,
		`{"maxWidth":-1}`,
		`{"maxWidth":null}`,
		`{"maxWidth":80.5}`,
		`{"indentSize":null}`,
		`{"indentSize":0}`,
		`{"indentSize":3}`,
		`{"indentSize":"2"}`,
	} {
		writeFixture(test, "ogfmt.json", config)
		status, err := run([]string{"-w", "."}, nil, io.Discard, io.Discard)

		if status != 2 || err == nil ||
			!strings.Contains(err.Error(), "ogfmt.json") {
			test.Fatalf(
				"expected config error for %s, got %d, %v",
				config,
				status,
				err,
			)
		}
	}
}

func TestInitConfig(test *testing.T) {
	test.Chdir(test.TempDir())
	var output bytes.Buffer
	status, err := run([]string{"init"}, nil, &output, io.Discard)

	if status != 0 || err != nil ||
		!strings.Contains(output.String(), configName) {
		test.Fatalf("init returned %d, %v, %q", status, err, output.String())
	}

	data, err := os.ReadFile(configName)

	if err != nil {
		test.Fatal(err)
	}

	var config struct {
		MaxWidth   int
		IndentSize int
		Ignore     []string
	}

	if err := json.Unmarshal(
		data,
		&config,
	); err != nil || config.MaxWidth != 80 ||
		config.IndentSize != 4 || config.Ignore == nil ||
		len(config.Ignore) != 0 {
		test.Fatalf("invalid starter config: %s (%v)", data, err)
	}

	const existing = `{"maxWidth":120,"ignore":["generated/"]}`
	writeFixture(test, configName, existing)
	status, err = run([]string{"init"}, nil, io.Discard, io.Discard)

	if status != 2 || err == nil {
		test.Fatalf("expected init to fail, got %d, %v", status, err)
	}

	data, err = os.ReadFile(configName)

	if err != nil || string(data) != existing {
		test.Fatalf("existing config changed: %q, %v", data, err)
	}
}

func TestNestedFormattingOptions(test *testing.T) {
	test.Chdir(test.TempDir())
	writeFixture(test, configName, `{"indentSize":2,"maxWidth":38}`)
	writeFixture(test, "narrow/ogfmt.json", `{"indentSize":4}`)
	writeFixture(test, "wide/ogfmt.json", `{"maxWidth":120}`)
	const source = `package cats
func send(){
save(firstName, lastName, ownerName)
}
`
	const flat = `package cats

func send() {
  save(firstName, lastName, ownerName)
}
`
	const wrapped = `package cats

func send() {
    save(
        firstName,
        lastName,
        ownerName,
    )
}
`
	files := map[string]string{
		"root.go":      flat,
		"wide/send.go": flat,
	}

	for index := range 12 {
		files[fmt.Sprintf("narrow/send%d.go", index)] = wrapped
	}

	for path := range files {
		writeFixture(test, path, source)
	}

	for _, args := range [][]string{{"-w", "."}, {"--check", "."}} {
		status, err := run(args, nil, io.Discard, io.Discard)

		if err != nil || status != 0 {
			test.Fatalf("%v returned %d, %v", args, status, err)
		}
	}

	for path, expected := range files {
		actual, err := os.ReadFile(path)

		if err != nil || string(actual) != expected {
			test.Fatalf("%s: got %q, %v, want %q", path, actual, err, expected)
		}
	}
}

func TestWidthAndSpaceIndentationOnStdin(test *testing.T) {
	test.Chdir(test.TempDir())
	writeFixture(test, configName, `{"indentSize":2,"maxWidth":120}`)
	message := strings.Repeat("word ", 17) + "end"
	source :=
		"package cats\n\nfunc send() {\n  switch kind {\n    case cat:\n      show(\"" +
			message +
			"\")\n\n    default:\n      show(`hello\n\tworld`)\n  }\n}\n"

	for _, args := range [][]string{nil, {"--stdin-filepath", "cats.go"}} {
		var output bytes.Buffer
		status, err := run(args, strings.NewReader(source), &output, io.Discard)

		if err != nil || status != 0 || output.String() != source {
			test.Fatalf(
				"stdin: got %q, %v, want %q",
				output.String(),
				err,
				source,
			)
		}
	}
}

func TestProjectIgnoreStopsAtRepository(test *testing.T) {
	test.Chdir(test.TempDir())
	writeFixture(test, "ogfmt.json", `{"ignore":["*.go"]}`)
	writeFixture(test, "nested/.git/HEAD", "")
	writeFixture(test, "nested/code.go", "package  nested\n")
	status, err := run(
		[]string{"--check", "nested/code.go"},
		nil,
		io.Discard,
		io.Discard,
	)

	if status != 1 || err != nil {
		test.Fatalf("expected separate project, got %d, %v", status, err)
	}
}
