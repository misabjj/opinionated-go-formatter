package main

import (
	"bytes"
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
