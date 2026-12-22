package recall

import "fmt"

// Project says where the knowledge files are and how many to describe.
type Project struct {
	Root, Docs string
	Max        int
}

// Query is what happened in a session: a prompt, opened files, or both.
type Query struct {
	SessionID, AgentID string // the main agent is ""
	Prompt             string
	Paths              []string // relative to the root
}

// Lookup returns the list for q, "" if there is nothing new, and warnings not
// yet shown.
func (p Project) Lookup(q Query) (list string, warnings []string) {
	session, err := OpenSession(q.SessionID)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("can't remember what was listed: %v", err))
	}
	files, loadWarnings := Load(p.Root, p.Docs)
	warnings = append(warnings, loadWarnings...)
	list = Format(session.NewFiles(q.AgentID, Match(files, q.Prompt, q.Paths)), p.Max)
	return list, session.NewWarnings(warnings)
}

// RelPaths returns those of paths that lie in the project, relative to its
// root. Relative ones start at base, or at the root if base is "".
func (p Project) RelPaths(base string, paths []string) []string {
	if base == "" {
		base = p.Root
	}
	var out []string
	for _, path := range paths {
		if rel, ok := RelPath(p.Root, base, path); ok {
			out = append(out, rel)
		}
	}
	return out
}
