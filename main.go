package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	ignore "github.com/sabhiram/go-gitignore"
)

func main() {
	status, err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)

	if err != nil {
		fmt.Fprintln(os.Stderr, "opinionated-go-formatter:", err)
		os.Exit(2)
	}

	os.Exit(status)
}

func run(args []string, in io.Reader, out, stderr io.Writer) (int, error) {
	if len(args) > 0 && args[0] == "init" {
		if len(args) != 1 {
			return 2, errors.New("usage: opinionated-go-formatter init")
		}

		if err := initConfig(); err != nil {
			return 2, err
		}

		fmt.Fprintln(out, "Created", configName)

		return 0, nil
	}

	flags := flag.NewFlagSet("opinionated-go-formatter", flag.ContinueOnError)
	flags.SetOutput(stderr)

	flags.Usage = func() {
		fmt.Fprintln(
			stderr,
			`Usage: opinionated-go-formatter [options] [file.go | directory ...]
       opinionated-go-formatter init

With no paths, read stdin and write to stdout.
Run init to create ogfmt.json in the current directory.`,
		)
		flags.PrintDefaults()
	}

	var write bool
	flags.BoolVar(&write, "w", false, "replace changed files atomically")
	flags.BoolVar(&write, "write", false, "alias for -w")
	check := flags.Bool(
		"check",
		false,
		"list changed paths and exit 1 if formatting differs",
	)
	gap := flags.String(
		"error-gap",
		"blank",
		"spacing before error checks: blank, compact or preserve",
	)
	stdinPath := flags.String(
		"stdin-filepath", "", "use this file path for stdin configuration",
	)
	version := flags.Bool("version", false, "print version")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, nil
		}

		return 2, err
	}

	if *version {
		fmt.Fprintln(out, "opinionated-go-formatter 0.6.0")

		return 0, nil
	}

	if *gap != "blank" && *gap != "compact" && *gap != "preserve" {
		return 2, errors.New("invalid --error-gap")
	}

	if write && *check {
		return 2, errors.New("choose either -w or --check")
	}

	if *stdinPath != "" && flags.NArg() != 0 {
		return 2, errors.New("--stdin-filepath requires stdin")
	}

	if flags.NArg() == 0 {
		if write || *check {
			return 2, errors.New("-w and --check require a path")
		}

		rules, ignored, err := rulesForTarget(*stdinPath, *stdinPath == "")

		if err != nil {
			return 2, err
		}

		if ignored {
			_, err := io.Copy(out, in)

			return 0, err
		}

		src, err := io.ReadAll(in)

		if err != nil {
			return 2, err
		}

		code, err := rules.options.formatGo(src, *gap)

		if err != nil {
			return 2, err
		}

		_, err = out.Write(code)

		return 0, err
	}

	status := 0

	emit := func(path string, src, code []byte) error {
		var err error

		switch {
			case !write && !*check:
				_, err = out.Write(code)

			case bytes.Equal(src, code):
				return nil

			case *check:
				status = 1
				_, err = fmt.Fprintln(out, path)

			default:
				err = replace(path, src, code)
		}

		return err
	}

	const batchSize = 64
	var pending []formatJob

	flush := func() error {
		err := formatBatch(pending, *gap, emit)
		pending = pending[:0]

		return err
	}

	visit := func(path string, options formatOptions) error {
		pending = append(pending, formatJob{path, options})

		if len(pending) == batchSize {
			return flush()
		}

		return nil
	}

	for _, root := range flags.Args() {
		info, err := os.Lstat(root)

		if err != nil {
			return 2, err
		}

		rules, ignored, err := rulesForTarget(root, info.IsDir())

		if err != nil {
			return 2, err
		}

		if ignored {
			continue
		}

		switch {
			case info.IsDir():
				err = walk(root, rules, visit)

			case info.Mode().IsRegular() && filepath.Ext(root) == ".go":
				err = visit(root, rules.options)

			default:
				return 2,
					fmt.Errorf("expected a Go file or directory: %s", root)
		}

		if err == nil {
			err = flush()
		}

		if err != nil {
			return 2, err
		}
	}

	return status, nil
}

type formatJob struct {
	path    string
	options formatOptions
}

// Workers read and format independently. Only the caller writes results so
// stdout, diagnostics, and -w stay in the original traversal order.
func formatBatch(
	jobs []formatJob,
	gap string,
	emit func(string, []byte, []byte) error,
) error {
	if len(jobs) == 0 {
		return nil
	}

	type fileResult struct {
		src, code []byte
		err       error
	}
	results := make([]fileResult, len(jobs))
	var next atomic.Int32

	work := func() {
		for {
			fileIndex := int(next.Add(1)) - 1

			if fileIndex >= len(jobs) {
				return
			}

			job := jobs[fileIndex]
			result := &results[fileIndex]
			result.src, result.err = os.ReadFile(job.path)

			if result.err == nil {
				result.code, result.err = job.options.formatGo(result.src, gap)

				if result.err != nil {
					result.err = fmt.Errorf(
						"%s: %w",
						job.path,
						result.err,
					)
				}
			}
		}
	}

	var wg sync.WaitGroup

	if len(jobs) >= 8 {
		workerCount := min(4, runtime.GOMAXPROCS(0))

		for range workerCount - 1 {
			wg.Go(work)
		}
	}

	work()
	wg.Wait()

	for fileIndex, result := range results {
		if result.err != nil {
			return result.err
		}

		if err := emit(
			jobs[fileIndex].path,
			result.src,
			result.code,
		); err != nil {
			return err
		}
	}

	return nil
}

func walk(
	dir string,
	rules projectRules,
	visit func(string, formatOptions) error,
) error {
	absolute, err := filepath.Abs(dir)

	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return err
	}

	for _, name := range []string{".gitignore", ".ignore"} {
		pattern, err := ignore.CompileIgnoreFile(filepath.Join(dir, name))

		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			return err
		}

		rules.ignoreRules = append(
			rules.ignoreRules,
			ruleSet{absolute, pattern},
		)
	}

	for _, entry := range entries {
		name := entry.Name()

		if strings.HasPrefix(name, ".") || name == "target" ||
			name == "node_modules" ||
			name == "vendor" ||
			entry.Type()&os.ModeSymlink != 0 {
			continue
		}

		path := filepath.Join(dir, name)

		if !entry.IsDir() &&
			(!entry.Type().IsRegular() || filepath.Ext(name) != ".go") {
			continue
		}

		target := filepath.Join(absolute, name)

		if rules.matches(target, entry.IsDir()) {
			continue
		}

		if entry.IsDir() {
			childRules, err := rules.withConfig(target)

			if err != nil {
				return err
			}

			if err := walk(path, childRules, visit); err != nil {
				return err
			}
		} else if err := visit(path, rules.options); err != nil {
			return err
		}
	}

	return nil
}

func replace(path string, original, code []byte) error {
	info, err := os.Lstat(path)

	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".opinionated-go-formatter-*")

	if err != nil {
		return err
	}

	defer os.Remove(tmp.Name())
	_, err = tmp.Write(code)

	if err == nil {
		err = tmp.Chmod(info.Mode().Perm())
	}

	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return err
	}

	current, err := os.ReadFile(path)

	if err != nil {
		return err
	}

	if !bytes.Equal(current, original) {
		return fmt.Errorf("%s changed during formatting", path)
	}

	return os.Rename(tmp.Name(), path)
}
