package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestParallelOrderAndWrite(test *testing.T) {
	dir := test.TempDir()
	var expected, checks bytes.Buffer

	for fileIndex := range 137 {
		file := filepath.Join(dir, fmt.Sprintf("file%03d.go", fileIndex))

		if err := os.WriteFile(
			file,
			[]byte(
				fmt.Sprintf(
					"package example\nvar value%d=%d\n",
					fileIndex,
					fileIndex,
				),
			),
			0640,
		); err != nil {
			test.Fatal(err)
		}

		fmt.Fprintf(
			&expected,
			"package example\n\nvar value%d = %d\n",
			fileIndex,
			fileIndex,
		)
		fmt.Fprintln(&checks, file)
	}

	check := func(want string, status int, args ...string) {
		test.Helper()
		var got bytes.Buffer
		code, err := run(append(args, dir), nil, &got, io.Discard)

		if err != nil || code != status || got.String() != want {
			test.Fatalf("incorrect output or status %d %v", code, err)
		}
	}

	check(expected.String(), 0)
	check(checks.String(), 1, "--check")
	check("", 0, "-w")
	check("", 0, "--check")
	check(expected.String(), 0)
}

func TestParallelFirstError(test *testing.T) {
	dir := test.TempDir()
	const invalid = "package example\nfunc ("

	for fileIndex := range 15 {
		file := filepath.Join(dir, fmt.Sprintf("%02d.go", fileIndex))
		content := "package example\nvar value=1\n"

		if fileIndex == 3 || fileIndex == 6 {
			content = invalid
		}

		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			test.Fatal(err)
		}
	}

	status, err := run([]string{"-w", dir}, nil, io.Discard, io.Discard)

	if status != 2 || err == nil ||
		!bytes.Contains([]byte(err.Error()), []byte("03.go")) {
		test.Fatalf("expected first error, got %v", err)
	}

	for _, name := range []string{"03.go", "06.go"} {
		src, readErr := os.ReadFile(filepath.Join(dir, name))

		if readErr != nil || string(src) != invalid {
			test.Fatal("invalid source modified")
		}
	}
}
