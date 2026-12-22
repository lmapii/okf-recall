package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeDoc(t *testing.T, root, name, header string) {
	t.Helper()
	writeFile(t, root, "docs/okf/"+name, "---\ntype: X\n"+header+"\n---\n")
}

func runCheck(root string, args ...string) (code int, out, errOut string) {
	var o, e strings.Builder
	code = run(append([]string{"check", "--root", root, "--docs", "docs/okf"}, args...), nil, &o, &e)
	return code, o.String(), e.String()
}

const (
	good    = "description: D\ntags: [a]"
	never   = "description: D"
	backend = "description: D\nx-okf-recall-applies-to: ['backend/**']"

	neverText   = "never listed: has neither tags nor x-okf-recall-applies-to\n"
	backendLine = "docs/okf/b.md: warning: \"backend/**\" matches no file\n"
)

func TestCheckCommand(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "")
	t.Setenv("GITHUB_WORKSPACE", "")

	for _, c := range []struct {
		name, doc, header, project string
		args                       []string
		code                       int
		out, errPart               string
	}{
		{name: "good", doc: "a.md", header: good},
		{name: "warning", doc: "b.md", header: backend, out: backendLine},
		{name: "strict", doc: "b.md", header: backend, args: []string{"--strict"}, code: 1, out: backendLine},
		{name: "strict without findings", doc: "a.md", header: good, args: []string{"--strict"}},
		{name: "error", doc: "a.md", header: never, code: 1, out: "docs/okf/a.md: error: " + neverText},
		{name: "no folder", code: 1, out: "error: knowledge folder docs/okf not found\n"},
		{name: "ignore", doc: "b.md", header: backend, project: "backend/x.ts",
			args: []string{"--ignore", "other/**", "--ignore", "backend/**", "--strict"}, code: 1, out: backendLine},
		{name: "invalid ignore", doc: "a.md", header: good, args: []string{"--ignore", "["}, code: 1, errPart: `"["`},
		{name: "ignore with trailing slash", doc: "b.md", header: backend, project: "backend/x.ts",
			args: []string{"--ignore", "backend/"}, out: backendLine},
		{name: "ignore with leading dot", doc: "b.md", header: backend, project: "backend/x.ts",
			args: []string{"--ignore", "./backend/**"}, out: backendLine},
		{name: "absolute ignore", doc: "a.md", header: good, args: []string{"--ignore", "/backend"}, code: 1, errPart: "start at --root"},
		{name: "max", doc: "a.md", header: good, args: []string{"--max", "3"}, code: 1, errPart: "max"},
		{name: "help", doc: "a.md", header: good, args: []string{"-h"}, out: usage},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			if c.doc != "" {
				writeDoc(t, root, c.doc, c.header)
			}
			if c.project != "" {
				writeFile(t, root, c.project, "")
			}
			code, out, errOut := runCheck(root, c.args...)
			if code != c.code || out != c.out || !strings.Contains(errOut, c.errPart) || (c.errPart == "") != (errOut == "") {
				t.Errorf("got %d, %q, %q", code, out, errOut)
			}
		})
	}
}

func TestCheckAnnotations(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, "app")
	writeDoc(t, root, "a,b.md", never)
	writeDoc(t, root, "a.md", never)
	writeDoc(t, root, "b.md", backend)
	writeDoc(t, root, "c.md", "description: D\nx-okf-recall-applies-to: ['100%/**']")
	t.Setenv("GITHUB_ACTIONS", "true")

	t.Setenv("GITHUB_WORKSPACE", root)
	want := "::error file=docs/okf/a%2Cb.md::docs/okf/a,b.md: " + neverText +
		"::error file=docs/okf/a.md::docs/okf/a.md: " + neverText +
		"::warning file=docs/okf/b.md::docs/okf/b.md: \"backend/**\" matches no file\n" +
		"::warning file=docs/okf/c.md::docs/okf/c.md: \"100%25/**\" matches no file\n"
	if code, out, _ := runCheck(root); code != 1 || out != want {
		t.Errorf("got %d, %q, want %q", code, out, want)
	}

	t.Setenv("GITHUB_WORKSPACE", workspace)
	if _, out, _ := runCheck(root); !strings.HasPrefix(out, "::error file=app/docs/okf/a%2Cb.md::docs/okf/a,b.md: ") {
		t.Errorf("root below the workspace: got %q", out)
	}

	if code, out, _ := runCheck(t.TempDir()); code != 1 || out != "::error::knowledge folder docs/okf not found\n" {
		t.Errorf("no folder: got %d, %q", code, out)
	}
}

func TestAnnotationEscaping(t *testing.T) {
	if got := escape("a%b\r\nc", false); got != "a%25b%0D%0Ac" {
		t.Errorf("message: %q", got)
	}
	if got := escape("a:b,c", true); got != "a%3Ab%2Cc" {
		t.Errorf("property: %q", got)
	}
	if got := escape("a:b,c", false); got != "a:b,c" {
		t.Errorf("message: %q", got)
	}
}
