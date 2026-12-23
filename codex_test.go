package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// callCodex sends an event to the hook and returns what the agent and the user get.
func callCodex(t *testing.T, ev map[string]any, args ...string) (context, message string) {
	t.Helper()
	in, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	var o, e strings.Builder
	if code := run(append([]string{"hook", "codex"}, args...), strings.NewReader(string(in)), &o, &e); code != 0 || e.Len() > 0 {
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

func codexTool(name string, input any) map[string]any {
	return map[string]any{"hook_event_name": "PostToolUse", "tool_name": name, "tool_input": input}
}

func codexShell(command string) map[string]any {
	return codexTool("Bash", map[string]any{"command": command})
}

func TestCodexHook(t *testing.T) {
	root := setup(t)
	backend := filepath.Join(root, "backend")
	prompt := func(s string) map[string]any {
		return map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": s}
	}
	noInput := codexTool("Bash", nil)
	delete(noInput, "tool_input")
	for i, c := range []struct {
		name   string
		cwd    string
		event  map[string]any
		listed bool
	}{
		{"tag", root, prompt("Add an order state"), true},
		{"mention in a subfolder", backend, prompt("@orders.ts"), true},
		{"cat", root, codexShell("cat backend/orders.ts"), true},
		{"long command", root, codexShell(`sed -n '1,200p' "backend/orders.ts" && rg -n 'foo|bar' other.go`), true},
		{"last of several files", root, codexShell("cat a.go b.go; nl -ba backend/orders.ts"), true},
		{"pipe without spaces", root, codexShell("cat backend/orders.ts|head"), true},
		{"and without spaces", root, codexShell("cat backend/orders.ts&&ls"), true},
		{"option", root, codexShell("tool --file=backend/orders.ts"), true},
		{"escaped quotes", root, codexShell(`bash -lc "cat \"backend/orders.ts\""`), true},
		{"in a subfolder", backend, codexShell("cat orders.ts"), true},
		{"absolute path", root, codexShell("cat '" + filepath.Join(backend, "orders.ts") + "'"), true},
		{"patch", root, codexTool("apply_patch", map[string]any{
			"command": "*** Begin Patch\n*** Update File: backend/orders.ts\n@@\n-1\n+2\n*** End Patch\n"}), true},
		{"folder", root, codexShell("ls backend"), false},
		{"changed folder", root, codexShell("cd backend && cat orders.ts"), false},
		{"other tool", root, codexTool("update_plan", map[string]any{"plan": "backend/orders.ts"}), false},
		{"other tool with a command", root, codexTool("other", map[string]any{"command": "cat backend/orders.ts"}), false},
		{"number", root, codexTool("Bash", 5), false},
		{"null", root, codexTool("Bash", nil), false},
		{"no command", root, codexTool("Bash", map[string]any{}), false},
		{"command is a number", root, codexTool("Bash", map[string]any{"command": 5}), false},
		{"no input", root, noInput, false},
	} {
		c.event["session_id"], c.event["cwd"] = fmt.Sprint("s", i), c.cwd
		got, message := callCodex(t, c.event, "--root", root, "--docs", "docs/okf")
		if strings.HasSuffix(got, line) != c.listed || (!c.listed && got != "") {
			t.Errorf("%s: %q", c.name, got)
		}
		if strings.Count(message, "\n") > 0 || !strings.Contains(message, "bad.md") {
			t.Errorf("%s: unexpected message %q", c.name, message)
		}
	}
}

func TestCodexSession(t *testing.T) {
	root := setup(t)
	call := func(ev map[string]any) string {
		t.Helper()
		ev["session_id"], ev["cwd"] = "s", root
		context, _ := callCodex(t, ev, "--root", root, "--docs", "docs/okf")
		return context
	}
	read := func(agent string) map[string]any {
		ev := codexShell("cat backend/orders.ts")
		if agent != "" {
			ev["agent_id"] = agent
		}
		return ev
	}
	start := func(source string) map[string]any {
		return map[string]any{"hook_event_name": "SessionStart", "source": source}
	}
	for _, c := range []struct {
		name   string
		event  map[string]any
		listed bool
	}{
		{"first", read(""), true},
		{"second", read(""), false},
		{"subagent", read("sub"), true},
		{"resume", start("resume"), false},
		{"after resume", read(""), false},
		{"compact", start("compact"), false},
		{"after compact", read(""), true},
	} {
		if got := call(c.event); strings.HasSuffix(got, line) != c.listed {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}

func TestCodexWarnsOnce(t *testing.T) {
	root := setup(t)
	writeFile(t, root, ".okf-recall.yaml", "nonsense: 1\n")
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"broken config", []string{"--root", root}, ".okf-recall.yaml"},
		{"missing folder", []string{"--root", root, "--docs", "missing"}, "missing"},
	} {
		for i, ev := range []map[string]any{
			{"hook_event_name": "UserPromptSubmit", "prompt": "hi"},
			codexShell("cat backend/orders.ts"),
		} {
			ev["session_id"], ev["cwd"] = c.name, root
			context, message := callCodex(t, ev, c.args...)
			if first := i == 0; strings.Contains(message, c.want) != first || (!first && message != "") || context != "" {
				t.Errorf("%s, event %d: %q, %q", c.name, i, context, message)
			}
		}
	}
}

// The knowledge can have its own repo, next to the code.
func TestCodexSeparateRepo(t *testing.T) {
	setup(t)
	workspace := t.TempDir()
	app := filepath.Join(workspace, "app")
	writeFile(t, app, "backend/orders.ts", "")
	writeFile(t, workspace, "knowledge/okf/states.md", "---\ntype: Reference\ndescription: States.\nx-okf-recall-applies-to: ['backend/**']\n---\n")
	ev := codexShell("cat backend/orders.ts")
	ev["session_id"], ev["cwd"] = "s", app
	context, message := callCodex(t, ev, "--root", app, "--docs", "../knowledge/okf")
	if !strings.HasSuffix(context, "- ../knowledge/okf/states.md [Reference]: States.\n") || message != "" {
		t.Errorf("%q, %q", context, message)
	}
}
