package recall

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Finding is a problem that keeps a knowledge file from being listed, or from
// being useful in the list.
type Finding struct {
	Path    string // like File.Path; empty if the knowledge folder is missing
	Message string
	Error   bool // otherwise a warning
}

func (f Finding) String() string {
	if f.Path == "" {
		return f.Message
	}
	return f.Path + ": " + f.Message
}

// Check reports problems with the knowledge files below docs, sorted by path.
// Project files that match one of the ignore patterns, which must be valid,
// don't count when looking for path patterns that match nothing.
func Check(root, docs string, ignore []string) []Finding {
	files, findings, misplaced := load(root, docs)
	for _, p := range misplaced {
		findings = append(findings, Finding{p, "never listed: the header must start on the first line", true})
	}
	dead := deadPatterns(root, files, ignore)
	for _, f := range files {
		warn := func(format string, args ...any) {
			findings = append(findings, Finding{Path: f.Path, Message: fmt.Sprintf(format, args...)})
		}
		if allBlank(f.Tags) && allBlank(f.AppliesTo) {
			findings = append(findings, Finding{f.Path, "never listed: has neither tags nor x-okf-recall-applies-to", true})
		}
		for _, tag := range f.Tags {
			if strings.Contains(tag, ",") {
				warn(`tag "%s" contains a comma: write several tags as [a, b]`, oneLine(tag))
			}
		}
		for _, p := range f.AppliesTo {
			if dead[p] {
				warn(`"%s" matches no file`, p)
			}
		}
		if isBlank(f.Description) {
			if isBlank(f.Title) {
				warn("no description or title: the agent sees only the path")
			} else {
				warn("no description: the agent sees only the title")
			}
		}
	}
	slices.SortStableFunc(findings, func(a, b Finding) int { return cmp.Compare(a.Path, b.Path) })
	return findings
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

func allBlank(items []string) bool {
	return !slices.ContainsFunc(items, func(s string) bool { return !isBlank(s) })
}

// deadPatterns returns the path patterns of files that match no file below
// root. It looks at the disk rather than asking git, because the hooks also
// match files that git ignores.
func deadPatterns(root string, files []File, ignore []string) map[string]bool {
	dead := map[string]bool{}
	for _, f := range files {
		for _, p := range f.AppliesTo {
			if !isBlank(p) {
				dead[p] = true
			}
		}
	}

	fsys := os.DirFS(root)
	// The callback never returns an error, so neither does WalkDir.
	_ = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if len(dead) == 0 {
			return fs.SkipAll
		}
		if err != nil || name == "." {
			return nil // what can't be read can't match
		}
		ignored := slices.ContainsFunc(ignore, func(p string) bool { return doublestar.MatchUnvalidated(p, name) })
		if d.IsDir() {
			if ignored || d.Name() == ".git" || d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if ignored {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if info, err := fs.Stat(fsys, name); err != nil || info.IsDir() {
				return nil
			}
		}
		for p := range dead {
			if doublestar.MatchUnvalidated(p, name) {
				delete(dead, p)
			}
		}
		return nil
	})
	return dead
}
