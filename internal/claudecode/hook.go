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

// Event is what Claude Code sends to a hook.
type Event struct {
	Name      string          `json:"hook_event_name"`
	SessionID string          `json:"session_id"`
	AgentID   string          `json:"agent_id"` // only set inside a subagent
	Cwd       string          `json:"cwd"`
	Source    string          `json:"source"`
	Prompt    string          `json:"prompt"`
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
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
func Run(data []byte, out io.Writer, p recall.Project) error {
	return Answer(data, out, p, func(ev Event) []string {
		var input struct {
			FilePath string `json:"file_path"`
		}
		if json.Unmarshal(ev.ToolInput, &input) != nil {
			return nil
		}
		return p.RelPaths("", []string{input.FilePath})
	})
}

// Answer is Run for any agent with the same event format. toolPaths returns the
// files a tool was used on, relative to the root.
func Answer(data []byte, out io.Writer, p recall.Project, toolPaths func(Event) []string) error {
	var ev Event
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("can't read hook event: %w", err)
	}

	q := recall.Query{SessionID: ev.SessionID, AgentID: ev.AgentID}
	switch ev.Name {
	case "SessionStart":
		if ev.Source != "compact" {
			return nil
		}
		session, err := recall.OpenSession(ev.SessionID)
		if err != nil {
			return err
		}
		return session.Reset(ev.AgentID)
	case "UserPromptSubmit":
		q.Prompt = ev.Prompt
		q.Paths = p.RelPaths(ev.Cwd, recall.PromptPaths(ev.Prompt))
	case "PostToolUse":
		q.Paths = toolPaths(ev)
	default:
		return nil
	}

	list, warnings := p.Lookup(q)
	var o output
	if list != "" {
		o.Specific = &specific{ev.Name, list}
	}
	if len(warnings) > 0 {
		o.SystemMessage = "okf-recall: " + strings.Join(warnings, "\nokf-recall: ")
	}
	if o == (output{}) {
		return nil
	}
	return json.NewEncoder(out).Encode(o)
}

// Warn reports an error to the user without disturbing the session.
func Warn(_ []byte, out io.Writer, err error) {
	_ = json.NewEncoder(out).Encode(output{SystemMessage: "okf-recall: " + err.Error()})
}
