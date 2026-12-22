package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// callCopilot sends an event to the hook and returns the context it adds.
func callCopilot(t *testing.T, event string, args ...string) string {
	t.Helper()
	var o, e strings.Builder
	code := run(append([]string{"hook", "copilot"}, args...), strings.NewReader(event), &o, &e)
	if code != 0 || e.Len() > 0 {
		t.Fatalf("exit %d, stderr %q", code, e.String())
	}
	if o.Len() == 0 {
		return ""
	}
	var res struct {
		AdditionalContext string `json:"additionalContext"`
	}
	dec := json.NewDecoder(strings.NewReader(o.String()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&res); err != nil || res.AdditionalContext == "" {
		t.Fatalf("unexpected output %q: %v", o.String(), err)
	}
	return res.AdditionalContext
}

func copilotEvent(t *testing.T, session, cwd string, fields map[string]any) string {
	t.Helper()
	ev := map[string]any{"sessionId": session, "timestamp": 1797967988680, "cwd": cwd}
	for k, v := range fields {
		ev[k] = v
	}
	data, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCopilotHook(t *testing.T) {
	root := setup(t)
	backend := filepath.Join(root, "backend")
	orders := map[string]any{"path": filepath.Join(backend, "orders.ts")}
	tool := func(name string, args any) map[string]any {
		return map[string]any{"toolName": name, "toolArgs": args}
	}
	for i, c := range []struct {
		name   string
		cwd    string
		fields map[string]any
		listed bool
	}{
		{"tag", root, map[string]any{"prompt": "Add an order state"}, true},
		{"mention in a subfolder", backend, map[string]any{"prompt": "@orders.ts"}, true},
		{"view", root, tool("view", orders), true},
		{"edit", root, tool("edit", orders), true},
		{"create", root, tool("create", orders), true},
		{"patch", root, tool("apply_patch",
			"*** Begin Patch\n*** Update File: backend/orders.ts\n@@\n-1\n+2\n*** End Patch\n"), true},
		{"patch with a move", root, tool("apply_patch",
			"*** Begin Patch\r\n*** Add File: other.txt\r\n+x\r\n*** Update File: old.ts\r\n*** Move to: backend/orders.ts\r\n@@\r\n-1\r\n+2\r\n*** End Patch\r\n"), true},
		{"patch in a subfolder", backend, tool("apply_patch",
			"*** Begin Patch\n*** Delete File: orders.ts\n*** End Patch\n"), true},
		{"shell", root, tool("bash", map[string]any{"command": "cat backend/orders.ts"}), false},
		{"number", root, tool("view", 5), false},
		{"null", root, tool("view", nil), false},
		{"no path", root, tool("view", map[string]any{}), false},
		{"path is a number", root, tool("view", map[string]any{"path": 5}), false},
		{"no arguments", root, map[string]any{"toolName": "view"}, false},
	} {
		got := callCopilot(t, copilotEvent(t, fmt.Sprint("s", i), c.cwd, c.fields), "--root", root, "--docs", "docs/okf")
		if strings.HasSuffix(got, line) != c.listed {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestCopilotSession(t *testing.T) {
	root := setup(t)
	call := func(fields map[string]any) string {
		t.Helper()
		return callCopilot(t, copilotEvent(t, "s", root, fields), "--root", root, "--docs", "docs/okf")
	}
	view := map[string]any{"toolName": "view", "toolArgs": map[string]any{"path": filepath.Join(root, "backend", "orders.ts")}}

	if c := call(map[string]any{"prompt": "hi"}); !strings.Contains(c, "bad.md") || strings.Contains(c, line) {
		t.Errorf("first prompt: %q", c)
	}
	if c := call(view); !strings.HasSuffix(c, line) || strings.Contains(c, "bad.md") {
		t.Errorf("first view: %q", c)
	}
	if c := call(view); c != "" {
		t.Errorf("listed twice: %q", c)
	}
	if c := call(map[string]any{"trigger": "auto"}); c != "" {
		t.Errorf("compaction: %q", c)
	}
	if c := call(view); !strings.HasSuffix(c, line) || strings.Contains(c, "bad.md") {
		t.Errorf("after compaction: %q", c)
	}
}

// The hook then fails on every event, but the agent should be told only once.
func TestCopilotBrokenConfig(t *testing.T) {
	root := setup(t)
	writeFile(t, root, ".okf-recall.yaml", "nonsense: 1\n")
	call := func(fields map[string]any) string {
		t.Helper()
		return callCopilot(t, copilotEvent(t, "s", root, fields), "--root", root)
	}
	// Copilot drops this output, so the warning must not be used up here.
	if c := call(map[string]any{"trigger": "auto"}); c != "" {
		t.Errorf("compaction: %q", c)
	}
	if c := call(map[string]any{"prompt": "hi"}); !strings.Contains(c, ".okf-recall.yaml") {
		t.Errorf("prompt: %q", c)
	}
	if c := call(map[string]any{"toolName": "view", "toolArgs": map[string]any{"path": "backend/orders.ts"}}); c != "" {
		t.Errorf("warned twice: %q", c)
	}
}

func TestCopilotUnreadableEvent(t *testing.T) {
	root := setup(t)
	if c := callCopilot(t, "not json", "--root", root, "--docs", "docs/okf"); !strings.Contains(c, "okf-recall") {
		t.Errorf("no warning: %q", c)
	}
}
