package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v4"
)

// configFile holds a project's settings. It is read from --root, and only if
// --docs is not given: options and file are never mixed.
const configFile = ".okf-recall.yaml"

const defaultMax = 5

type config struct {
	Docs   string   `yaml:"docs"`
	Max    int      `yaml:"max"`
	Ignore []string `yaml:"ignore"`
}

// readConfig sets docs, max and ignore in o from the file in o.root.
func readConfig(o *options) error {
	data, err := os.ReadFile(filepath.Join(o.root, configFile))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no --docs given, and no %s in %s", configFile, o.root)
	}
	if err != nil {
		return err
	}

	c := config{Max: defaultMax}
	if err := yaml.Load(data, &c, yaml.WithKnownFields()); err != nil {
		// Library errors can span lines.
		return fmt.Errorf("%s: %s", configFile, strings.Join(strings.Fields(err.Error()), " "))
	}
	if c.Docs == "" {
		return fmt.Errorf("%s: docs is missing", configFile)
	}
	for i, p := range c.Ignore {
		if c.Ignore[i], err = ignorePattern(p); err != nil {
			return fmt.Errorf("%s: ignore: %q: %w", configFile, p, err)
		}
	}
	o.docs, o.max, o.ignore = c.Docs, c.Max, c.Ignore
	return nil
}

// ignorePattern checks p and returns it in the form that recall.Check needs.
func ignorePattern(p string) (string, error) {
	if strings.HasPrefix(p, "/") {
		return "", errors.New("path patterns start at --root, without a leading /")
	}
	// Common spellings of a folder that would never match.
	p = strings.TrimRight(strings.TrimPrefix(p, "./"), "/")
	if p == "" || !doublestar.ValidatePattern(p) {
		return "", errors.New("invalid path pattern")
	}
	return p, nil
}
