package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func setup(t *testing.T) (root string) {
	t.Helper()
	cache := t.TempDir()
	for _, v := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} {
		t.Setenv(v, cache)
	}
	root = t.TempDir()
	docs := filepath.Join(root, "docs", "okf")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"states.md": "---\ntype: Reference\ndescription: States.\ntags: [order state]\nx-okf-recall-applies-to: ['backend/**/orders*']\n---\n",
		"bad.md":    "---\ntitle: No type\n---\n",
	} {
		if err := os.WriteFile(filepath.Join(docs, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const line = "- docs/okf/states.md [Reference]: States.\n"

func TestMatchCommand(t *testing.T) {
	root := setup(t)
	call := func(args ...string) (code int, out, errOut string) {
		var o, e strings.Builder
		code = run(append([]string{"match", "--root", root, "--docs", "docs/okf"}, args...), nil, &o, &e)
		return code, o.String(), e.String()
	}
	for _, args := range [][]string{
		{"--prompt", "what order states exist"},
		{"--prompt", "edit @backend/api/orders.ts"},
		{"--file", "backend/api/orders.ts"},
		{"--file", filepath.Join(root, "backend", "orders.ts")},
	} {
		code, out, errOut := call(args...)
		if code != 0 || !strings.HasSuffix(out, line) || !strings.Contains(errOut, "bad.md: type is missing") {
			t.Errorf("%q: %d, %q, %q", args, code, out, errOut)
		}
	}
	if code, out, _ := call("--file", "frontend/x.ts"); code != 0 || out != "" {
		t.Errorf("no match: %d, %q", code, out)
	}
	if code, _, errOut := call(); code != 1 || errOut == "" {
		t.Errorf("no input: %d, %q", code, errOut)
	}
	call("--session", "s", "--file", "backend/orders.ts")
	if _, out, errOut := call("--session", "s", "--file", "backend/orders.ts"); out != "" || errOut != "" {
		t.Errorf("repeat in session: %q, %q", out, errOut)
	}
}

func TestMatchDefaultMax(t *testing.T) {
	root := setup(t)
	for i := 1; i <= 6; i++ {
		writeDoc(t, root, fmt.Sprintf("m%d.md", i), "description: D\ntags: [many]")
	}
	var o, e strings.Builder
	if code := run([]string{"match", "--root", root, "--docs", "docs/okf", "--prompt", "many"}, nil, &o, &e); code != 0 {
		t.Fatalf("exit %d, %q", code, e.String())
	}
	out := o.String()
	for i := 1; i <= 5; i++ {
		if want := fmt.Sprintf("- docs/okf/m%d.md [X]: D\n", i); !strings.Contains(out, want) {
			t.Errorf("%q missing in %q", want, out)
		}
	}
	if !strings.Contains(out, "docs/okf/m6.md") || strings.Contains(out, "docs/okf/m6.md [X]") {
		t.Errorf("the sixth file should be listed by path only: %q", out)
	}
}

func TestHook(t *testing.T) {
	root := setup(t)
	call := func(ev map[string]any) (context, message string) {
		t.Helper()
		ev["session_id"] = "s"
		in, _ := json.Marshal(ev)
		var o, e strings.Builder
		if code := run([]string{"hook", "claude-code", "--root", root, "--docs", "docs/okf"}, strings.NewReader(string(in)), &o, &e); code != 0 || e.Len() > 0 {
			t.Fatalf("exit %d, stderr %q", code, e.String())
		}
		if o.Len() == 0 {
			return "", ""
		}
		var res struct {
			HookSpecificOutput struct{ HookEventName, AdditionalContext string }
			SystemMessage      string
		}
		if err := json.Unmarshal([]byte(o.String()), &res); err != nil {
			t.Fatal(err)
		}
		if res.HookSpecificOutput.AdditionalContext != "" && res.HookSpecificOutput.HookEventName != ev["hook_event_name"] {
			t.Errorf("wrong event name in %s", o.String())
		}
		return res.HookSpecificOutput.AdditionalContext, res.SystemMessage
	}
	read := func(agent string) map[string]any {
		return map[string]any{"hook_event_name": "PostToolUse", "agent_id": agent,
			"tool_input": map[string]any{"file_path": filepath.Join(root, "backend", "orders.ts")}}
	}

	if c, m := call(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "hi"}); c != "" || !strings.Contains(m, "bad.md") {
		t.Errorf("first prompt: %q, %q", c, m)
	}
	// Relative mentions start at the folder Claude Code runs in.
	if c, m := call(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "@orders.ts", "cwd": filepath.Join(root, "backend")}); !strings.HasSuffix(c, line) || m != "" {
		t.Errorf("mention: %q, %q", c, m)
	}
	if c, _ := call(read("")); c != "" {
		t.Errorf("listed twice: %q", c)
	}
	if c, _ := call(read("sub")); !strings.HasSuffix(c, line) {
		t.Errorf("subagent: %q", c)
	}
	call(map[string]any{"hook_event_name": "SessionStart", "source": "resume"})
	if c, _ := call(read("")); c != "" {
		t.Errorf("listed again after resume: %q", c)
	}
	call(map[string]any{"hook_event_name": "SessionStart", "source": "compact"})
	if c, _ := call(read("")); !strings.HasSuffix(c, line) {
		t.Errorf("after compaction: %q", c)
	}
}

// Exit code 2 would block the user's prompt.
func TestHookNeverFails(t *testing.T) {
	root := setup(t)
	for _, c := range []struct {
		args  []string
		stdin string
	}{
		{[]string{"--root", root}, "{}"},
		{[]string{"--docs", "docs/okf", "--nonsense"}, "{}"},
		{[]string{"--docs", "docs/okf"}, "not json"},
	} {
		var o, e strings.Builder
		code := run(append([]string{"hook", "claude-code"}, c.args...), strings.NewReader(c.stdin), &o, &e)
		if code != 0 || !strings.Contains(o.String(), `"systemMessage"`) {
			t.Errorf("%q: exit %d, %q", c.args, code, o.String())
		}
	}
	var o, e strings.Builder
	if code := run([]string{"hook", "unknown"}, nil, &o, &e); code != 1 {
		t.Errorf("unknown harness: exit %d", code)
	}
}

func TestVersion(t *testing.T) {
	tagged := &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}
	if v := versionOf(tagged, true); v != "v1.2.3" {
		t.Errorf("tagged: %q", v)
	}
	if v := versionOf(nil, false); v != "unknown" {
		t.Errorf("no build info: %q", v)
	}
	if v := versionOf(&debug.BuildInfo{}, true); v != "unknown" {
		t.Errorf("empty version: %q", v)
	}
	var o, e strings.Builder
	code := run([]string{"--version"}, nil, &o, &e)
	if code != 0 || !strings.HasPrefix(o.String(), "okf-recall ") || !strings.HasSuffix(o.String(), "\n") || e.Len() > 0 {
		t.Errorf("command: %d, %q, %q", code, o.String(), e.String())
	}
}
