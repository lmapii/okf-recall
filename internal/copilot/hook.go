// Package copilot translates between GitHub Copilot hook events and recall.
// Event format: https://docs.github.com/en/copilot/reference/hooks-reference
//
// Despite what is written there, userPromptSubmitted accepts additionalContext
// (seen with Copilot CLI 1.0.129).
package copilot

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/lmapii/okf-recall/internal/recall"
)

// An event doesn't say what it is, but each kind has its own fields.
type event struct {
	SessionID string          `json:"sessionId"`
	Cwd       string          `json:"cwd"`
	Prompt    string          `json:"prompt"`   // userPromptSubmitted
	ToolName  string          `json:"toolName"` // postToolUse
	ToolArgs  json.RawMessage `json:"toolArgs"` // postToolUse
	Trigger   string          `json:"trigger"`  // preCompact
}

type output struct {
	AdditionalContext string `json:"additionalContext"`
}

// Run answers one hook event. It writes nothing if there is nothing to say.
func Run(data []byte, out io.Writer, p recall.Project) error {
	var ev event
	if err := json.Unmarshal(data, &ev); err != nil {
		return fmt.Errorf("can't read hook event: %w", err)
	}

	q := recall.Query{SessionID: ev.SessionID}
	switch {
	case ev.ToolName != "":
		q.Paths = p.RelPaths(ev.Cwd, toolPaths(ev.ToolArgs))
	case ev.Trigger != "":
		session, err := recall.OpenSession(ev.SessionID)
		if err != nil {
			return err
		}
		return session.Reset("")
	case ev.Prompt != "":
		q.Prompt = ev.Prompt
		q.Paths = p.RelPaths(ev.Cwd, recall.PromptPaths(ev.Prompt))
	default:
		return nil
	}

	list, warnings := p.Lookup(q)
	return write(out, list, warnings)
}

// Warn reports an error once per session.
func Warn(data []byte, out io.Writer, err error) {
	var ev event
	_ = json.Unmarshal(data, &ev)
	if ev.Trigger != "" {
		return // Copilot drops the output of preCompact
	}
	session, _ := recall.OpenSession(ev.SessionID)
	_ = write(out, "", session.NewWarnings([]string{err.Error()}))
}

// write adds the warnings to the context, because Copilot has no known way for
// a hook to show them to the user directly.
func write(out io.Writer, list string, warnings []string) error {
	var parts []string
	for _, w := range warnings {
		parts = append(parts, "okf-recall warning, please tell the user: "+w+"\n")
	}
	if list != "" {
		if len(parts) > 0 {
			parts = append(parts, "\n")
		}
		parts = append(parts, list)
	}
	if len(parts) == 0 {
		return nil
	}
	return json.NewEncoder(out).Encode(output{strings.Join(parts, "")})
}

var patchFileRE = regexp.MustCompile(`(?m)^\*\*\* (?:(?:Add|Update|Delete) File|Move to): (.+?)\r?$`)

// toolPaths returns the files a tool was used on: view, edit and create have a
// path, apply_patch gets the patch itself.
func toolPaths(args json.RawMessage) []string {
	var file struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(args, &file) == nil {
		return []string{file.Path}
	}
	var patch string
	if json.Unmarshal(args, &patch) != nil {
		return nil
	}
	var paths []string
	for _, m := range patchFileRE.FindAllStringSubmatch(patch, -1) {
		paths = append(paths, m[1])
	}
	return paths
}
