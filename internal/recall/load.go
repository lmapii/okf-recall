// Package recall finds the knowledge files relevant to a prompt or a code file.
// It contains nothing specific to one harness.
package recall

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v4"
)

// File is the header of one knowledge file.
type File struct {
	Path        string `yaml:"-"` // relative to the workspace root, forward slashes
	Type        string `yaml:"type"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Tags        list   `yaml:"tags"`
	Status      string `yaml:"status"`
	AppliesTo   list   `yaml:"x-okf-recall-applies-to"`
}

// list also accepts a single item without brackets, as OKF requires.
type list []string

func (l *list) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		var item string
		if err := n.Decode(&item); err != nil {
			return err
		}
		*l = nil
		if item != "" {
			*l = list{item}
		}
		return nil
	}
	return n.Decode((*[]string)(l))
}

// Load reads the headers of all stable knowledge files below docs, a folder
// relative to root. Files that can't be used are described in warnings.
func Load(root, docs string) (files []File, warnings []string) {
	files, findings, _ := load(root, docs)
	for _, f := range findings {
		warnings = append(warnings, f.String())
	}
	return files, warnings
}

// load also returns the paths of misplaced headers, which only Check reports:
// for matching, these are files without a header.
func load(root, docs string) (files []File, findings []Finding, misplaced []string) {
	fail := func(path, message string) {
		findings = append(findings, Finding{path, message, true})
	}
	docs = slashed(docs)
	// os.DirFS, unlike filepath.WalkDir, also follows docs if it is a symlink.
	fsys := os.DirFS(filepath.Join(root, filepath.FromSlash(docs)))

	// The callback never returns an error, so neither does WalkDir.
	_ = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		full := path.Join(docs, name)
		if err != nil {
			if name == "." && errors.Is(err, fs.ErrNotExist) {
				fail("", fmt.Sprintf("knowledge folder %s not found", full))
			} else {
				fail(full, err.Error())
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		base := path.Base(name)
		if !strings.EqualFold(path.Ext(base), ".md") || base == "index.md" || base == "log.md" {
			return nil
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			fail(full, err.Error())
			return nil
		}
		f, ok, err := parseHeader(data)
		if err != nil {
			fail(full, err.Error())
			return nil
		}
		if !ok && hasMisplacedHeader(data) {
			misplaced = append(misplaced, full)
		}
		if ok && f.Status == "stable" {
			f.Path = full
			files = append(files, f)
		}
		return nil
	})
	return files, findings, misplaced
}

// parseHeader returns ok == false if data has no YAML header at all.
func parseHeader(data []byte) (f File, ok bool, err error) {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	first, rest, _ := bytes.Cut(data, []byte("\n"))
	if !isFence(first) {
		return f, false, nil
	}
	var header []byte
	for closed := false; !closed; {
		if len(rest) == 0 {
			return f, false, errors.New("header is not closed with ---")
		}
		var line []byte
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		if closed = isFence(line); !closed {
			header = append(append(header, line...), '\n')
		}
	}

	if err := yaml.Unmarshal(header, &f); err != nil {
		// Library errors can span lines; a warning should not.
		return f, false, fmt.Errorf("can't read header: %s", oneLine(err.Error()))
	}
	if strings.TrimSpace(f.Type) == "" {
		return f, false, errors.New("type is missing")
	}
	switch f.Status {
	case "":
		f.Status = "stable"
	case "draft", "stable", "deprecated":
	default:
		return f, false, fmt.Errorf("unknown status %q (use draft, stable or deprecated)", f.Status)
	}
	for _, p := range f.AppliesTo {
		if !doublestar.ValidatePattern(p) {
			return f, false, fmt.Errorf("invalid path pattern %q", p)
		}
	}
	return f, true, nil
}

// hasMisplacedHeader reports whether blank lines come before the header.
func hasMisplacedHeader(data []byte) bool {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	first, _, _ := bytes.Cut(bytes.TrimSpace(data), []byte("\n"))
	return isFence(first)
}

func isFence(line []byte) bool {
	return string(bytes.TrimRight(line, " \t\r")) == "---"
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
