package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

const configName = "ogfmt.json"
const defaultMaxWidth = 80
const defaultTabWidth = 4

type formatOptions struct {
	maxWidth   int
	indentSize int // Zero preserves Go's tab indentation.
}

type projectRules struct {
	ignoreRules
	options formatOptions
}

func initConfig() error {
	file, err := os.OpenFile(
		configName,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0644,
	)

	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists", configName)
	}

	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(file, `{
  "maxWidth": %d,
  "indentSize": %d,
  "ignore": []
}
`, defaultMaxWidth, defaultTabWidth)

	if closeErr := file.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		os.Remove(configName)
	}

	return err
}

type ruleSet struct {
	base  string
	rules *ignore.GitIgnore
}

type ignoreRules []ruleSet

func (rules ignoreRules) matches(path string, directory bool) bool {
	for _, set := range rules {
		relative, err := filepath.Rel(set.base, path)

		if err != nil || relative == "." {
			continue
		}

		if directory {
			relative += "/"
		}

		if set.rules.MatchesPath(relative) {
			return true
		}
	}

	return false
}

func (rules projectRules) withConfig(dir string) (projectRules, error) {
	path := filepath.Join(dir, configName)
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return rules, nil
	}

	if err != nil {
		return rules, err
	}

	config := &struct {
		MaxWidth   *int            `json:"maxWidth"`
		IndentSize json.RawMessage `json:"indentSize"`
		Ignore     []string        `json:"ignore"`
	}{
		MaxWidth: &rules.options.maxWidth,
		Ignore:   []string{},
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&config); err != nil {
		return rules, fmt.Errorf("%s: %w", path, err)
	}

	if config == nil || decoder.Decode(new(any)) != io.EOF {
		return rules, fmt.Errorf("%s: expected one JSON object", path)
	}

	if config.MaxWidth == nil || *config.MaxWidth < 1 {
		return rules,
			fmt.Errorf("%s: maxWidth must be a positive integer", path)
	}

	if config.IndentSize != nil {
		var spaces int

		err := json.Unmarshal(config.IndentSize, &spaces)

		if err != nil || (spaces != 2 && spaces != 4) {
			return rules, fmt.Errorf("%s: indentSize must be 2 or 4", path)
		}

		rules.options.indentSize = spaces
	}

	if config.Ignore == nil {
		return rules, fmt.Errorf("%s: ignore must be an array", path)
	}

	for _, pattern := range config.Ignore {
		if strings.TrimSpace(pattern) == "" {
			return rules, fmt.Errorf("%s: empty ignore pattern", path)
		}
	}

	if len(config.Ignore) == 0 {
		return rules, nil
	}

	patterns := ignore.CompileIgnoreLines(config.Ignore...)

	rules.ignoreRules = append(rules.ignoreRules, ruleSet{dir, patterns})

	return rules, nil
}

// Find the repository boundary, then apply configs from the top down.
// An ignored directory can contain its own unreadable or invalid config.
func rulesForTarget(path string, directory bool) (projectRules, bool, error) {
	var rules projectRules
	rules.options.maxWidth = defaultMaxWidth
	absolute, err := filepath.Abs(path)

	if err != nil {
		return rules, false, err
	}

	dir := absolute

	if !directory {
		dir = filepath.Dir(absolute)
	}

	var ancestors []string

	for {
		ancestors = append(ancestors, dir)
		parent := filepath.Dir(dir)
		_, err := os.Lstat(filepath.Join(dir, ".git"))

		if err == nil || parent == dir {
			break
		}

		if !errors.Is(err, os.ErrNotExist) {
			return rules, false, err
		}

		dir = parent
	}

	for _, ancestor := range slices.Backward(ancestors) {
		if rules.matches(ancestor, true) {
			return rules, true, nil
		}

		rules, err = rules.withConfig(ancestor)

		if err != nil {
			return rules, false, err
		}
	}

	return rules, !directory && rules.matches(absolute, false), nil
}
