package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandName(test *testing.T) {
	var output, diagnostics bytes.Buffer
	status, err := run([]string{"--help"}, nil, &output, &diagnostics)

	if err != nil || status != 0 ||
		!strings.Contains(diagnostics.String(), "Usage: ogofmt ") ||
		!strings.Contains(diagnostics.String(), "ogofmt init") {
		test.Fatalf("unexpected help: %s (%v)", diagnostics.String(), err)
	}

	status, err = run([]string{"--version"}, nil, &output, &diagnostics)

	if err != nil || status != 0 ||
		!strings.HasPrefix(output.String(), "ogofmt ") {
		test.Fatalf("unexpected version: %s (%v)", output.String(), err)
	}
}

func TestCheckWriteAndRepeat(test *testing.T) {
	dir := test.TempDir()
	path := filepath.Join(dir, "example.go")
	src := "package example\n\nfunc process() {\n\tdata, err := read()\n\tif " +
		"err != nil {\n\t\treturn\n\t}\n}\n"

	if err := os.WriteFile(path, []byte(src), 0640); err != nil {
		test.Fatal(err)
	}

	check := func(want int, expected string, args ...string) {
		test.Helper()
		var output bytes.Buffer
		status, err := run(args, nil, &output, io.Discard)

		if err != nil || status != want {
			test.Fatalf("%v: status %d, %v", args, status, err)
		}

		if want == 1 && output.String() != path+"\n" {
			test.Fatal(output.String())
		}

		if data, err := os.ReadFile(
			path,
		); err != nil || string(data) != expected {
			test.Fatalf("unexpected file %q %v", data, err)
		}
	}

	blank := strings.Replace(src, "read()\n", "read()\n\n", 1)
	check(1, src, "--check", dir)
	check(0, src, "--error-gap", "preserve", "--check", path)
	check(0, blank, "-w", path)
	check(0, blank, "--check", dir)
	check(0, src, "--error-gap", "compact", "-w", path)
}

func TestNeverRewriteInvalidGo(test *testing.T) {
	path := filepath.Join(test.TempDir(), "bad.go")
	const src = "package example\nfunc ("

	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		test.Fatal(err)
	}

	status, err := run([]string{"-w", path}, nil, io.Discard, io.Discard)

	if status != 2 || err == nil {
		test.Fatal("expected parse error")
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != src {
		test.Fatal("invalid source modified")
	}
}

func TestStdin(test *testing.T) {
	var buf bytes.Buffer
	status, err := run(
		nil,
		strings.NewReader("package example\nvar  count=1"),
		&buf,
		io.Discard,
	)

	if err != nil || status != 0 ||
		buf.String() != "package example\n\nvar count = 1\n" {
		test.Fatalf("status %d %v %q", status, err, buf.String())
	}
}

func TestChainedStatementOnStdin(test *testing.T) {
	input := "client.Resource().Store(Values{\"name\": \"Miso\"}).AssertOK()\n"
	expected := "client.\n\tResource().\n\tStore(Values{\n\t\t\"name\": " +
		"\"Miso\",\n\t}).\n\tAssertOK()\n"
	checkFormatting(test, input, expected)
}
