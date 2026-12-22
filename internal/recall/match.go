package recall

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bmatcuk/doublestar/v4"
)

// Match returns the files with a tag that occurs in prompt, or a path pattern
// that matches one of paths. Paths are relative to the workspace root.
func Match(files []File, prompt string, paths []string) []File {
	text := strings.ToLower(oneLine(prompt))
	var matched []File
	for _, f := range files {
		if hasTag(f, text) || appliesTo(f, paths) {
			matched = append(matched, f)
		}
	}
	return matched
}

func hasTag(f File, text string) bool {
	for _, tag := range f.Tags {
		if containsWord(text, strings.ToLower(oneLine(tag))) {
			return true
		}
	}
	return false
}

// containsWord reports whether word occurs in text as a whole word, optionally
// followed by a plural "s".
func containsWord(text, word string) bool {
	if word == "" {
		return false
	}
	for start := 0; ; {
		i := strings.Index(text[start:], word)
		if i < 0 {
			return false
		}
		i += start
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after := text[i+len(word):]
		if !isWordRune(before) && (startsNoWord(after) ||
			strings.HasPrefix(after, "s") && startsNoWord(after[1:])) {
			return true
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		start = i + size
	}
}

func startsNoWord(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return !isWordRune(r)
}

// isWordRune is false for utf8.RuneError, which stands for the end of the text.
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func appliesTo(f File, paths []string) bool {
	for _, pattern := range f.AppliesTo {
		for _, p := range paths {
			if doublestar.MatchUnvalidated(pattern, p) {
				return true
			}
		}
	}
	return false
}

// Format returns the list for the agent, or "" if there are no files. Files
// beyond max are listed by path only.
func Format(files []File, max int) string {
	if len(files) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Relevant team knowledge. Open what applies to your task before continuing.\n\n")
	for i, f := range files {
		if i >= max {
			fmt.Fprintf(&b, "- %s\n", f.Path)
			continue
		}
		text := oneLine(f.Description)
		if text == "" {
			text = oneLine(f.Title)
		}
		fmt.Fprintf(&b, "- %s [%s]", f.Path, oneLine(f.Type))
		if text != "" {
			b.WriteString(": " + text)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
