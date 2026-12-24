package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckWriteAndRepeat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example.go")
	src := "package p\n\nfunc f() {\n\tx, err := read()\n\tif err != nil {\n\t\treturn\n\t}\n}\n"

	if err := os.WriteFile(path, []byte(src), 0640); err != nil {
		t.Fatal(err)
	}

	check := func(want int, expected string, args ...string) {
		t.Helper()
		var output bytes.Buffer
		status, err := run(args, nil, &output, io.Discard)
		if err != nil || status != want {
			t.Fatalf("%v: status %d, %v", args, status, err)
		}

		if want == 1 && output.String() != path+"\n" {
			t.Fatal(output.String())
		}

		if data, err := os.ReadFile(path); err != nil || string(data) != expected {
			t.Fatalf("unexpected file %q %v", data, err)
		}
	}

	blank := strings.Replace(src, "read()\n", "read()\n\n", 1)
	check(1, src, "--check", dir)
	check(0, src, "--error-gap", "preserve", "--check", path)
	check(0, blank, "-w", path)
	check(0, blank, "--check", dir)
	check(0, src, "--error-gap", "compact", "-w", path)
}

func TestNeverRewriteInvalidGo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.go")
	const src = "package p\nfunc ("

	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}

	status, err := run([]string{"-w", path}, nil, io.Discard, io.Discard)
	if status != 2 || err == nil {
		t.Fatal("expected parse error")
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != src {
		t.Fatal("invalid source modified")
	}
}

func TestStdin(t *testing.T) {
	var buf bytes.Buffer
	status, err := run(nil, strings.NewReader("package p\nvar  n=1"), &buf, io.Discard)
	if err != nil || status != 0 || buf.String() != "package p\n\nvar n = 1\n" {
		t.Fatalf("status %d %v %q", status, err, buf.String())
	}
}
