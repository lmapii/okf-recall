// Package codex translates between Codex hook events and recall. Codex uses the
// event format of Claude Code, but has other tools.
// Event format: https://learn.chatgpt.com/docs/hooks
package codex

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/lmapii/okf-recall/internal/claudecode"
	"github.com/lmapii/okf-recall/internal/recall"
)

// Run answers one hook event. It writes nothing if there is nothing to say.
func Run(data []byte, out io.Writer, p recall.Project) error {
	return claudecode.Answer(data, out, p, func(ev claudecode.Event) []string {
		return p.RelPaths(ev.Cwd, toolPaths(ev))
	})
}

// Warn reports an error to the user, once per session. Without that, a broken
// config file would be reported after every command.
func Warn(data []byte, out io.Writer, err error) {
	var ev claudecode.Event
	_ = json.Unmarshal(data, &ev)
	session, _ := recall.OpenSession(ev.SessionID)
	if len(session.NewWarnings([]string{err.Error()})) > 0 {
		claudecode.Warn(data, out, err)
	}
}

var shellSyntax = strings.NewReplacer(`\"`, `"`, "|", " ", "&", " ", "=", " ")

// toolPaths returns the files a tool was used on, as written. Codex has no tool
// to read files, it uses shell commands. So any file named in a command counts.
func toolPaths(ev claudecode.Event) []string {
	var input struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(ev.ToolInput, &input) != nil {
		return nil
	}
	switch ev.ToolName {
	case "Bash":
		return recall.PromptPaths(shellSyntax.Replace(input.Command))
	case "apply_patch":
		return recall.PatchPaths(input.Command)
	}
	return nil
}
