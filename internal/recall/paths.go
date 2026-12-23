package recall

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Paths are handled as plain strings rather than with path/filepath, so that
// Windows paths behave the same, and can be tested, on every platform.

var driveRE = regexp.MustCompile(`^[A-Za-z]:/`)

func slashed(p string) string { return strings.ReplaceAll(p, `\`, "/") }

func isAbs(p string) bool { return strings.HasPrefix(p, "/") || driveRE.MatchString(p) }

// RelPath returns p relative to root, with forward slashes. A relative p is
// taken to start at base. ok is false if p lies outside root.
func RelPath(root, base, p string) (rel string, ok bool) {
	if p == "" {
		return "", false
	}
	if !isAbs(slashed(p)) {
		p = base + "/" + p
	}
	if rel, ok := relTo(root, p); ok {
		return rel, true
	}
	// One side may go through a symlink, such as /tmp on macOS.
	realRoot, err1 := filepath.EvalSymlinks(root)
	realPath, err2 := filepath.EvalSymlinks(p)
	if err1 != nil || err2 != nil {
		return "", false
	}
	return relTo(realRoot, realPath)
}

func relTo(root, p string) (string, bool) {
	root, p = path.Clean(slashed(root)), path.Clean(slashed(p))
	prefix := strings.TrimSuffix(root, "/") + "/"
	if len(p) <= len(prefix) {
		return "", false
	}
	head := p[:len(prefix)]
	// Windows paths ignore case, most visibly in the drive letter.
	if head == prefix || (driveRE.MatchString(prefix) && strings.EqualFold(head, prefix)) {
		return p[len(prefix):], true
	}
	return "", false
}

var (
	quotedMentionRE = regexp.MustCompile(`@"([^"\n]+)"`)
	lineSuffixRE    = regexp.MustCompile(`(#L?\d+(-L?\d+)?|:\d+(:\d+|-\d+)?)$`)
	extensionRE     = regexp.MustCompile(`[^/]\.[A-Za-z][A-Za-z0-9]*$`)
)

// PromptPaths returns the files a prompt names, as written: anything marked
// with @, and words that end in a file extension. The files need not exist,
// because the prompt may ask to create them.
func PromptPaths(prompt string) []string {
	var found []string
	for _, m := range quotedMentionRE.FindAllStringSubmatch(prompt, -1) {
		found = append(found, m[1])
	}
	prompt = quotedMentionRE.ReplaceAllString(prompt, " ")

	words := strings.FieldsFunc(prompt, func(r rune) bool {
		return strings.ContainsRune(" \t\r\n\"'`<>,;", r)
	})
	for _, w := range words {
		if strings.Contains(w, "://") {
			continue
		}
		// Only unbalanced brackets are punctuation: folders can be called (app) or [id].
		w = strings.TrimRight(w, ".:!?*")
		for _, b := range []string{"()", "[]", "{}"} {
			if strings.HasPrefix(w, b[:1]) && !strings.Contains(w, b[1:]) {
				w = w[1:]
			}
			if strings.HasSuffix(w, b[1:]) && !strings.Contains(w, b[:1]) {
				w = w[:len(w)-1]
			}
			if strings.HasPrefix(w, b[:1]) && strings.HasSuffix(w, b[1:]) {
				w = w[1 : len(w)-1]
			}
		}
		w = strings.TrimRight(strings.TrimLeft(w, "*"), ".:!?*")
		w, mentioned := strings.CutPrefix(w, "@")
		w = slashed(lineSuffixRE.ReplaceAllString(w, ""))
		if w != "" && (mentioned || extensionRE.MatchString(w)) {
			found = append(found, w)
		}
	}
	return found
}

var patchFileRE = regexp.MustCompile(`(?m)^\*\*\* (?:(?:Add|Update|Delete) File|Move to): (.+?)\r?$`)

// PatchPaths returns the files a patch in the format of the apply_patch tool
// changes, as written. Codex and Copilot both have this tool.
func PatchPaths(patch string) []string {
	var paths []string
	for _, m := range patchFileRE.FindAllStringSubmatch(patch, -1) {
		paths = append(paths, m[1])
	}
	return paths
}
