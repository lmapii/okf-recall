// Package claudecode translates between Claude Code hook events and recall.
// Event format: https://code.claude.com/docs/en/hooks
package claudecode

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lmapii/okf-recall/internal/recall"
)

type event struct {
	Name      string `json:"hook_event_name"`
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"` // only set inside a subagent
	Cwd       string `json:"cwd"`
	Source    string `json:"source"`
	Prompt    string `json:"prompt"`
	ToolInput struct {
		FilePath string `json:"file_path"`
	} `json:"tool_input"`
}

type output struct {
	Specific      *specific `json:"hookSpecificOutput,omitempty"`
	SystemMessage string    `json:"systemMessage,omitempty"`
}

type specific struct {
	EventName         string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}

// Run answers one hook event. It writes nothing if there is nothing to say.
func Run(in io.Reader, out io.Writer, root, docs string, max int) error {
	var ev event
	if err := json.NewDecoder(in).Decode(&ev); err != nil {
		return fmt.Errorf("can't read hook event: %w", err)
	}

	var warnings []string
	session, err := recall.OpenSession(ev.SessionID)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("can't remember what was listed: %v", err))
	}

	var paths []string
	switch ev.Name {
	case "SessionStart":
		if ev.Source == "compact" {
			return session.Reset(ev.AgentID)
		}
		return nil
	case "UserPromptSubmit":
		base := ev.Cwd
		if base == "" {
			base = root
		}
		for _, p := range recall.PromptPaths(ev.Prompt) {
			if rel, ok := recall.RelPath(root, base, p); ok {
				paths = append(paths, rel)
			}
		}
	case "PostToolUse":
		ev.Prompt = ""
		if rel, ok := recall.RelPath(root, root, ev.ToolInput.FilePath); ok {
			paths = append(paths, rel)
		}
	default:
		return nil
	}

	files, loadWarnings := recall.Load(root, docs)
	warnings = append(warnings, loadWarnings...)
	list := recall.Format(session.NewFiles(ev.AgentID, recall.Match(files, ev.Prompt, paths)), max)

	var o output
	if list != "" {
		o.Specific = &specific{ev.Name, list}
	}
	if w := session.NewWarnings(warnings); len(w) > 0 {
		o.SystemMessage = "okf-recall: " + strings.Join(w, "\nokf-recall: ")
	}
	if o == (output{}) {
		return nil
	}
	return json.NewEncoder(out).Encode(o)
}

// Warn reports an error to the user without disturbing the session.
func Warn(out io.Writer, err error) {
	_ = json.NewEncoder(out).Encode(output{SystemMessage: "okf-recall: " + err.Error()})
}
