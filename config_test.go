package main

import (
	"strings"
	"testing"
)

func TestConfigCheck(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITHUB_WORKSPACE", "")

	const docs = "docs: docs/okf\n"
	for _, c := range []struct {
		name, config string // no file if config is "-"
		args         []string
		code         int
		out          string
		errParts     []string
	}{
		{name: "docs only", config: docs},
		{name: "all settings", config: docs + "max: 3\nignore: [\"other/**\", \"backend/**\"]\n", out: backendLine},
		{name: "ignore with trailing slash", config: docs + "ignore: [backend/]\n", out: backendLine},
		{name: "ignore with leading dot", config: docs + "ignore: [./backend/**]\n", out: backendLine},
		{name: "strict", config: docs + "ignore: [\"backend/**\"]\n", args: []string{"--strict"}, code: 1, out: backendLine},
		{name: "options win completely", config: docs + "ignore: [\"backend/**\"]\n", args: []string{"--docs", "docs/okf"}},
		{name: "broken but unused", config: "docs: [", args: []string{"--docs", "docs/okf"}},

		{name: "mixed", config: docs, args: []string{"--ignore", "x"}, code: 1, errParts: []string{"--ignore"}},
		{name: "empty --docs", config: docs, args: []string{"--docs", ""}, code: 1, errParts: []string{"--docs"}},
		{name: "no file", config: "-", code: 1, errParts: []string{"--docs", ".okf-recall.yaml"}},
		{name: "empty file", code: 1, errParts: []string{".okf-recall.yaml"}},
		{name: "no docs", config: "max: 3\n", code: 1, errParts: []string{"docs is missing"}},
		{name: "unknown key", config: docs + "ignores: [x]\n", code: 1, errParts: []string{"ignores"}},
		{name: "wrong type", config: docs + "max: many\n", code: 1, errParts: []string{"many"}},
		{name: "unquoted star", config: docs + "ignore:\n  - **/x\n", code: 1, errParts: []string{".okf-recall.yaml", "quotes"}},
		{name: "unquoted brace", config: docs + "ignore:\n  - {a,b}/**\n", code: 1, errParts: []string{"quotes"}},
		{name: "unquoted hash", config: docs + "ignore:\n  - \"a/**\"\n  - #b#/**\n", code: 1, errParts: []string{"item 2 is empty", "quotes"}},
		{name: "unquoted exclamation mark", config: docs + "ignore:\n  - !b/**\n", code: 1, errParts: []string{"item 1 is empty", "quotes"}},
		{name: "invalid pattern", config: docs + "ignore: [\"[\"]\n", code: 1, errParts: []string{`"["`}},
		{name: "absolute pattern", config: docs + "ignore: [/backend]\n", code: 1, errParts: []string{`"/backend"`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeDoc(t, root, "b.md", backend)
			writeFile(t, root, "backend/x.ts", "")
			if c.config != "-" {
				writeFile(t, root, ".okf-recall.yaml", c.config)
			}
			var o, e strings.Builder
			code := run(append([]string{"check", "--root", root}, c.args...), nil, &o, &e)
			if code != c.code || o.String() != c.out {
				t.Errorf("got %d, %q, %q", code, o.String(), e.String())
			}
			wantLines := 0
			if len(c.errParts) > 0 {
				wantLines = 1
			}
			if n := strings.Count(e.String(), "\n"); n != wantLines {
				t.Errorf("%d lines on stderr, want %d: %q", n, wantLines, e.String())
			}
			for _, part := range c.errParts {
				if !strings.Contains(e.String(), part) {
					t.Errorf("%q missing in %q", part, e.String())
				}
			}
		})
	}
}

func TestConfigMatch(t *testing.T) {
	root := setup(t)
	writeDoc(t, root, "x1.md", "description: D\ntags: [order state]")
	writeDoc(t, root, "x2.md", "description: D\ntags: [order state]")
	call := func(config string, args ...string) (code int, out, errOut string) {
		writeFile(t, root, ".okf-recall.yaml", config)
		var o, e strings.Builder
		code = run(append([]string{"match", "--root", root, "--prompt", "order state"}, args...), nil, &o, &e)
		return code, o.String(), e.String()
	}
	described := func(out string) int { return strings.Count(out, "]: ") }

	if code, out, errOut := call("docs: docs/okf\n"); code != 0 || described(out) != 3 {
		t.Errorf("default max: %d, %q, %q", code, out, errOut)
	}
	if code, out, errOut := call("docs: docs/okf\nmax: 1\n"); code != 0 || described(out) != 1 {
		t.Errorf("max 1: %d, %q, %q", code, out, errOut)
	}
	// match doesn't use ignore, but a mistake is reported anyway.
	if code, out, errOut := call("docs: docs/okf\nignore: [\"[\"]\n"); code != 1 || out != "" || !strings.Contains(errOut, `"["`) {
		t.Errorf("invalid ignore: %d, %q, %q", code, out, errOut)
	}
	// The same value as the default, so only its presence gives it away.
	if code, out, errOut := call("docs: docs/okf\n", "--max", "5"); code != 1 || out != "" || !strings.Contains(errOut, "--max") {
		t.Errorf("mixed: %d, %q, %q", code, out, errOut)
	}
}

func TestConfigHook(t *testing.T) {
	root := setup(t)
	writeDoc(t, root, "x1.md", "description: D\ntags: [order state]")
	call := func(config string) string {
		t.Helper()
		writeFile(t, root, ".okf-recall.yaml", config)
		event := `{"hook_event_name":"UserPromptSubmit","session_id":"s","prompt":"order state"}`
		var o, e strings.Builder
		if code := run([]string{"hook", "claude-code", "--root", root}, strings.NewReader(event), &o, &e); code != 0 || e.Len() > 0 {
			t.Errorf("exit %d, stderr %q", code, e.String())
		}
		return o.String()
	}
	if out := call("docs: docs/okf\nnonsense: 1\n"); !strings.Contains(out, `"systemMessage"`) || !strings.Contains(out, "nonsense") {
		t.Errorf("broken file: %q", out)
	}
	if out := call("docs: docs/okf\nmax: 1\n"); !strings.Contains(out, "docs/okf/states.md") || strings.Count(out, "]: ") != 1 {
		t.Errorf("good file: %q", out)
	}
}
