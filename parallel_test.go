package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestParallelOrderAndWrite(t *testing.T) {
	dir := t.TempDir()
	var expected, checks bytes.Buffer
	for i := range 137 {
		file := filepath.Join(dir, fmt.Sprintf("file%03d.go", i))

		if err := os.WriteFile(file, []byte(fmt.Sprintf("package p\nvar x%d=%d\n", i, i)), 0640); err != nil {
			t.Fatal(err)
		}

		fmt.Fprintf(&expected, "package p\n\nvar x%d = %d\n", i, i)
		fmt.Fprintln(&checks, file)
	}

	check := func(want string, status int, args ...string) {
		t.Helper()
		var got bytes.Buffer
		code, err := run(append(args, dir), nil, &got, io.Discard)
		if err != nil || code != status || got.String() != want {
			t.Fatalf("incorrect output or status %d %v", code, err)
		}
	}

	check(expected.String(), 0)
	check(checks.String(), 1, "--check")
	check("", 0, "-w")
	check("", 0, "--check")
	check(expected.String(), 0)
}

func TestParallelFirstError(t *testing.T) {
	dir := t.TempDir()
	const invalid = "package p\nfunc ("
	for i := range 15 {
		file := filepath.Join(dir, fmt.Sprintf("%02d.go", i))
		content := "package p\nvar x=1\n"
		if i == 3 || i == 6 {
			content = invalid
		}

		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	status, err := run([]string{"-w", dir}, nil, io.Discard, io.Discard)
	if status != 2 || err == nil || !bytes.Contains([]byte(err.Error()), []byte("03.go")) {
		t.Fatalf("expected first error, got %v", err)
	}

	for _, name := range []string{"03.go", "06.go"} {
		src, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil || string(src) != invalid {
			t.Fatal("invalid source modified")
		}
	}
}
