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

func (rules ignoreRules) withConfig(dir string) (ignoreRules, error) {
	path := filepath.Join(dir, configName)
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return rules, nil
	}

	if err != nil {
		return nil, err
	}

	config := &struct {
		Ignore []string `json:"ignore"`
	}{
		Ignore: []string{},
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if config == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("%s: expected one JSON object", path)
	}

	if config.Ignore == nil {
		return nil, fmt.Errorf("%s: ignore must be an array", path)
	}

	for _, pattern := range config.Ignore {
		if strings.TrimSpace(pattern) == "" {
			return nil, fmt.Errorf("%s: empty ignore pattern", path)
		}
	}

	if len(config.Ignore) == 0 {
		return rules, nil
	}

	patterns := ignore.CompileIgnoreLines(config.Ignore...)

	return append(rules, ruleSet{dir, patterns}), nil
}

// Find the repository boundary, then apply configs from the top down.
// An ignored directory can contain its own unreadable or invalid config.
func rulesForTarget(path string, directory bool) (ignoreRules, bool, error) {
	absolute, err := filepath.Abs(path)

	if err != nil {
		return nil, false, err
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
			return nil, false, err
		}

		dir = parent
	}

	var rules ignoreRules

	for _, ancestor := range slices.Backward(ancestors) {
		if rules.matches(ancestor, true) {
			return nil, true, nil
		}

		rules, err = rules.withConfig(ancestor)

		if err != nil {
			return nil, false, err
		}
	}

	return rules, !directory && rules.matches(absolute, false), nil
}
