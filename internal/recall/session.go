package recall

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Session remembers what was already shown. Each shown item is an empty file,
// so that hooks running in parallel need no locking. A nil Session remembers
// nothing.
type Session struct{ dir string }

const sessionMaxAge = 30 * 24 * time.Hour

// OpenSession returns the session with the given ID, or nil if id is empty.
func OpenSession(id string) (*Session, error) {
	if id == "" {
		return nil, nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	base := filepath.Join(cache, "okf-recall")
	dir := filepath.Join(base, key(id))
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		removeOld(base)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Session{dir}, nil
}

func removeOld(base string) {
	entries, _ := os.ReadDir(base)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > sessionMaxAge {
			_ = os.RemoveAll(filepath.Join(base, e.Name()))
		}
	}
}

// NewFiles returns the files not yet listed for agent and marks them as listed.
// The main agent is "".
func (s *Session) NewFiles(agent string, files []File) []File {
	var out []File
	for _, f := range files {
		if s.first("agent-"+key(agent), f.Path) {
			out = append(out, f)
		}
	}
	return out
}

// NewWarnings returns the warnings not yet shown and marks them as shown.
func (s *Session) NewWarnings(warnings []string) []string {
	var out []string
	for _, w := range warnings {
		if s.first("warnings", w) {
			out = append(out, w)
		}
	}
	return out
}

// Reset forgets which files were listed for agent.
func (s *Session) Reset(agent string) error {
	if s == nil {
		return nil
	}
	return os.RemoveAll(filepath.Join(s.dir, "agent-"+key(agent)))
}

// first is true if item is new, and also if that can't be determined: showing
// something twice is better than not at all.
func (s *Session) first(group, item string) bool {
	if s == nil {
		return true
	}
	dir := filepath.Join(s.dir, group)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return true
	}
	f, err := os.OpenFile(filepath.Join(dir, key(item)), os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return !errors.Is(err, fs.ErrExist)
	}
	_ = f.Close()
	return true
}

func key(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:16])
}
