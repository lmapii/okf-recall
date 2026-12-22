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

const quotesHint = "patterns with special characters need quotes"

type config struct {
	Docs   string    `yaml:"docs"`
	Max    int       `yaml:"max"`
	Ignore []*string `yaml:"ignore"` // the library drops empty items from a []string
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
		msg := strings.Join(strings.Fields(err.Error()), " ")
		// Anything but LoadErrors is a syntax error, most likely from a pattern.
		if values := (*yaml.LoadErrors)(nil); !errors.As(err, &values) {
			msg += " (" + quotesHint + ")"
		}
		return fmt.Errorf("%s: %s", configFile, msg)
	}
	if c.Docs == "" {
		return fmt.Errorf("%s: docs is missing", configFile)
	}
	for i, item := range c.Ignore {
		// YAML takes an unquoted # as a comment and ! as a type.
		if item == nil || *item == "" {
			return fmt.Errorf("%s: ignore: item %d is empty (%s)", configFile, i+1, quotesHint)
		}
		p, err := ignorePattern(*item)
		if err != nil {
			return fmt.Errorf("%s: ignore: %q: %w", configFile, *item, err)
		}
		o.ignore = append(o.ignore, p)
	}
	o.docs, o.max = c.Docs, c.Max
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
