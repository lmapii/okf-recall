package recall

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCheck(t *testing.T) {
	root := t.TempDir()
	write(t, root, "backend/api/orders.ts", "")
	for name, header := range map[string]string{
		"good":  "type: X\ndescription: D\ntags: [a]\nx-okf-recall-applies-to: ['backend/**/orders*']",
		"tags":  "type: X\ndescription: D\ntags: [a]",
		"paths": "type: X\ndescription: D\nx-okf-recall-applies-to: ['backend/**']",
		"draft": "type: X\nstatus: draft",
		"e1":    "description: D\ntags: [a]",
		"e2":    "type: X\ndescription: D",
		"e3":    "type: X\ndescription: D\ntags: ['']\nx-okf-recall-applies-to: [' ']",
		"w1":    "type: X\ndescription: D\nx-okf-recall-applies-to: ['gone/**', 'backend/**']",
		"w2":    "type: X\ntitle: T\ntags: [a]",
		"w3":    "type: X\ntags: [a]",
		"w4":    "type: X\ndescription: D\ntags: a, b",
	} {
		write(t, root, "docs/okf/"+name+".md", "---\n"+header+"\n---\n")
	}
	const never = "never listed: has neither tags nor x-okf-recall-applies-to"
	want := []Finding{
		{"docs/okf/e1.md", "type is missing", true},
		{"docs/okf/e2.md", never, true},
		{"docs/okf/e3.md", never, true},
		{"docs/okf/w1.md", `"gone/**" matches no file`, false},
		{"docs/okf/w2.md", "no description: the agent sees only the title", false},
		{"docs/okf/w3.md", "no description or title: the agent sees only the path", false},
		{"docs/okf/w4.md", `tag "a, b" contains a comma: write several tags as [a, b]`, false},
	}
	if got := Check(root, "docs/okf", nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got:\n%v\nwant:\n%v", got, want)
	}
}

func TestCheckMisplacedHeader(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/okf/a.md", "\n \r\n---\ntype: X\ndescription: D\ntags: [a]\n---\n")
	write(t, root, "docs/okf/plain.md", "\n# No header\n\n---\n")
	write(t, root, "docs/okf/empty.md", "\n")
	want := []Finding{{"docs/okf/a.md", "never listed: the header must start on the first line", true}}
	if got := Check(root, "docs/okf", nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if files, warnings := Load(root, "docs/okf"); len(files) != 0 || len(warnings) != 0 {
		t.Errorf("Load must stay silent, got %v, %q", files, warnings)
	}
}

func TestCheckMissingFolder(t *testing.T) {
	want := []Finding{{"", "knowledge folder docs/okf not found", true}}
	if got := Check(t.TempDir(), "docs/okf", nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// writePattern writes a knowledge file whose only possible finding is pattern.
func writePattern(t *testing.T, root, pattern string) {
	t.Helper()
	write(t, root, "docs/okf/a.md", "---\ntype: X\ndescription: D\nx-okf-recall-applies-to: '"+pattern+"'\n---\n")
}

func TestCheckProjectFiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"backend/a.ts", "node_modules/x/n.js", "backend/node_modules/m.js", ".git/config", "dist/out/b.js",
	} {
		write(t, root, name, "")
	}
	for _, c := range []struct {
		pattern string
		ignore  []string
		dead    bool
	}{
		{"backend/*.ts", nil, false},
		{"backend", nil, true}, // a folder; the hooks only see files
		{"./backend/**", nil, true},
		{"**/n.js", nil, true},
		{"**/m.js", nil, true},
		{".git/**", nil, true},
		{"dist/**", nil, false},
		{"dist/**", []string{"dist/**"}, true},
		{"dist/**", []string{"dist"}, true},
		{"dist/**", []string{"other/**", "{dist,build}/**"}, true},
		{"**/b.js", []string{"**/out/**"}, true},
		{"backend/*.ts", []string{"**/*.ts"}, true},
	} {
		writePattern(t, root, c.pattern)
		var want []Finding
		if c.dead {
			want = []Finding{{"docs/okf/a.md", `"` + c.pattern + `" matches no file`, false}}
		}
		if got := Check(root, "docs/okf", c.ignore); !reflect.DeepEqual(got, want) {
			t.Errorf("%q, ignore %q: got %v, want %v", c.pattern, c.ignore, got, want)
		}
	}
}

func TestCheckSymlinkedFolder(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, outside, "c.ts", "")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skip(err)
	}
	for _, pattern := range []string{"link", "link/**"} {
		writePattern(t, root, pattern)
		if got := Check(root, "docs/okf", nil); len(got) != 1 {
			t.Errorf("%q: got %v, want one warning", pattern, got)
		}
	}
}
