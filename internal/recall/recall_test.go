package recall

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

func write(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func filePaths(files []File) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

func TestLoad(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/okf/a.md", "---\ntype: Reference\ntitle: A\ntags: [x, 404]\nother: {a: 1}\n---\nBody\n---\n")
	write(t, root, "docs/okf/sub/crlf.md", "\uFEFF---\r\ntype: Decision\r\nstatus: stable\r\n---\r\nBody")
	write(t, root, "docs/okf/draft.md", "---\ntype: X\nstatus: draft\n---\n")
	write(t, root, "docs/okf/old.md", "---\ntype: X\nstatus: deprecated\n---\n")
	write(t, root, "docs/okf/plain.md", "# No header\n")
	write(t, root, "docs/okf/empty.md", "")
	write(t, root, "docs/okf/index.md", "---\nbroken: [\n---\n")
	write(t, root, "docs/okf/sub/log.md", "---\nbroken: [\n---\n")
	write(t, root, "docs/okf/notes.txt", "---\nbroken: [\n---\n")
	write(t, root, "docs/okf/w1.md", "---\ntype: [\n---\n")
	write(t, root, "docs/okf/w2.md", "---\ntitle: No type\n---\n")
	write(t, root, "docs/okf/w3.md", "---\ntype: X\nstatus: accepted\n---\n")
	write(t, root, "docs/okf/w4.md", "---\ntype: X\n")
	write(t, root, "docs/okf/w5.md", "---\ntype: X\nx-okf-recall-applies-to: ['a/[']\n---\n")
	write(t, root, "docs/okf/w6.md", "---\n---\n")

	files, warnings := Load(root, "docs/okf")
	if got, want := filePaths(files), []string{"docs/okf/a.md", "docs/okf/sub/crlf.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	if got := files[0].Tags; !reflect.DeepEqual(got, list{"x", "404"}) {
		t.Errorf("tags = %v", got)
	}
	if len(warnings) != 6 {
		t.Fatalf("want 6 warnings, got %q", warnings)
	}
	for i, w := range warnings {
		if want := "docs/okf/w" + string(rune('1'+i)) + ".md: "; !strings.HasPrefix(w, want) || strings.Contains(w, "\n") {
			t.Errorf("warning %q, want one line starting with %q", w, want)
		}
	}
}

func TestLoadMissingFolder(t *testing.T) {
	files, warnings := Load(t.TempDir(), "docs/okf")
	if len(files) != 0 || len(warnings) != 1 || !strings.Contains(warnings[0], "docs/okf not found") {
		t.Errorf("got %v, %q", files, warnings)
	}
}

func TestTags(t *testing.T) {
	for _, c := range []struct {
		tag, prompt string
		want        bool
	}{
		{"order state", "Add a new Order State.", true},
		{"order state", "all order\n  states!", true},
		{"Order State", "order state", true},
		{"order", "reorder it", false},
		{"order", "ordering", false},
		{"order", "orders_table", false},
		{"order", "reorder the order", true},
		{"order", "the order-form", true},
		{"class", "classes", false},
		{"c++", "use C++ here", true},
		{"über", "das Über", true},
		{"ber", "über", false},
		{"", "anything", false},
	} {
		got := Match([]File{{Tags: []string{c.tag}}}, c.prompt, nil)
		if (len(got) == 1) != c.want {
			t.Errorf("tag %q in %q: want %v", c.tag, c.prompt, c.want)
		}
	}
}

func TestAppliesTo(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"backend/**/orders*", "backend/api/orders.ts", true},
		{"backend/**/orders*", "backend/orders.ts", true},
		{"backend/**/orders*", "backend/a/b/orders.go", true},
		{"backend/**/orders*", "backend/orders/x.ts", false},
		{"backend/**/orders*", "x/backend/orders.ts", false},
		{"backend/*", "backend/a.ts", true},
		{"backend/*", "backend/api/a.ts", false},
		{"backend/api/**", "backend/api/v1/a.ts", true},
	} {
		got := Match([]File{{AppliesTo: []string{c.pattern}}}, "", []string{c.path})
		if (len(got) == 1) != c.want {
			t.Errorf("%q on %q: want %v", c.pattern, c.path, c.want)
		}
	}
}

func TestRelPath(t *testing.T) {
	for _, c := range []struct {
		root, base, path, want string
	}{
		{"/w", "/w", "/w/a/b.ts", "a/b.ts"},
		{"/w", "/w", "a/../b.ts", "b.ts"},
		{"/w", "/w/sub", "b.ts", "sub/b.ts"},
		{"/w", "/w/sub", "../b.ts", "b.ts"},
		{"/w", "/w", "/work/b.ts", ""},
		{"/w", "/w", "../b.ts", ""},
		{"/w", "/w", "/w", ""},
		{"/w", "/w", "", ""},
		{"/", "/", "/a.ts", "a.ts"},
		{`C:\w`, `C:\w`, `C:\w\a\B.ts`, "a/B.ts"},
		{`C:\w`, `C:\w`, `c:\W\a.ts`, "a.ts"},
		{`C:/w`, `C:/w`, `C:\w\a.ts`, "a.ts"},
		{`C:\w`, `C:\w\sub`, `x\a.ts`, "sub/x/a.ts"},
		{`C:\w`, `C:\w`, `D:\w\a.ts`, ""},
		{`\\srv\w`, `\\srv\w`, `\\srv\w\a.ts`, "a.ts"},
	} {
		got, ok := RelPath(c.root, c.base, c.path)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("RelPath(%q, %q, %q) = %q, %v, want %q", c.root, c.base, c.path, got, ok, c.want)
		}
	}
}

func TestRelPathSymlink(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "real/a.ts", "")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join(dir, "real"), link); err != nil {
		t.Skip(err)
	}
	if got, _ := RelPath(link, link, filepath.Join(dir, "real", "a.ts")); got != "a.ts" {
		t.Errorf("got %q", got)
	}
}

func TestPromptPaths(t *testing.T) {
	for _, c := range []struct {
		prompt string
		want   []string
	}{
		{"fix @backend/api/orders.ts, please", []string{"backend/api/orders.ts"}},
		{"see @Makefile.", []string{"Makefile"}},
		{`see @"my dir/a b.ts" now`, []string{"my dir/a b.ts"}},
		{"in backend/api/orders.ts:42 and `x/y.go`", []string{"backend/api/orders.ts", "x/y.go"}},
		{"@a/b.ts#L10-20", []string{"a/b.ts"}},
		{`@backend\api\orders.ts`, []string{"backend/api/orders.ts"}},
		{"(see a/b.ts) and @app/[id]/(x)/p.tsx", []string{"a/b.ts", "app/[id]/(x)/p.tsx"}},
		{"**a/b.ts**", []string{"a/b.ts"}},
		{"https://example.com/a/b.ts and/or 1.5 done.", nil},
	} {
		if got := PromptPaths(c.prompt); !reflect.DeepEqual(got, c.want) {
			t.Errorf("PromptPaths(%q) = %q, want %q", c.prompt, got, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	files := []File{
		{Path: "d/a.md", Type: "Decision", Title: "T", Description: "One\ntwo."},
		{Path: "d/b.md", Type: "Reference", Title: "Title"},
		{Path: "d/c.md", Type: "X", Description: "Hidden"},
	}
	want := "Relevant knowledge. Open what applies to your task before continuing.\n\n" +
		"- d/a.md [Decision]: One two.\n- d/b.md [Reference]: Title\n- d/c.md\n"
	if got := Format(files, 2); got != want {
		t.Errorf("got %q", got)
	}
	if got := Format(nil, 5); got != "" {
		t.Errorf("got %q", got)
	}
}

func isolateCache(t *testing.T) {
	dir := t.TempDir()
	for _, v := range []string{"XDG_CACHE_HOME", "HOME", "LocalAppData"} {
		t.Setenv(v, dir)
	}
}

func TestSession(t *testing.T) {
	isolateCache(t)
	open := func(id string) *Session {
		s, err := OpenSession(id)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	files := []File{{Path: "a.md"}}
	count := func(id, agent string, want int) {
		t.Helper()
		if got := len(open(id).NewFiles(agent, files)); got != want {
			t.Errorf("session %q agent %q: got %d files, want %d", id, agent, got, want)
		}
	}
	count("s1", "", 1)
	count("s1", "", 0)
	count("s1", "sub", 1)
	count("s1", "sub", 0)
	count("s2", "", 1)
	count("", "", 1)
	count("", "", 1)
	if err := open("s1").Reset(""); err != nil {
		t.Fatal(err)
	}
	count("s1", "", 1)
	count("s1", "sub", 0)

	if got := len(open("s1").NewWarnings([]string{"w", "w"})); got != 1 {
		t.Errorf("got %d warnings", got)
	}
}

func TestSessionParallel(t *testing.T) {
	isolateCache(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	for range 20 {
		wg.Go(func() {
			s, err := OpenSession("s")
			if err != nil {
				t.Error(err)
				return
			}
			n := len(s.NewFiles("", []File{{Path: "a.md"}}))
			mu.Lock()
			total += n
			mu.Unlock()
		})
	}
	wg.Wait()
	if total != 1 {
		t.Errorf("listed %d times, want once", total)
	}
}

// OKF: a consumer must accept one item as a list with one item, and must not
// split it at commas.
func TestSingleItemLists(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/one.md", "---\ntype: X\ntags: refund, partial\nx-okf-recall-applies-to: \"api/**\"\n---\n")
	write(t, root, "docs/number.md", "---\ntype: X\ntags: 404\n---\n")
	write(t, root, "docs/empty.md", "---\ntype: X\ntags:\nx-okf-recall-applies-to:\n---\n")
	files, warnings := Load(root, "docs")
	if len(files) != 3 || len(warnings) != 0 {
		t.Fatalf("got %v, warnings %q", files, warnings)
	}
	for _, c := range []struct {
		prompt string
		paths  []string
		want   []string
	}{
		{"a refund, partial", nil, []string{"docs/one.md"}},
		{"a refund", nil, nil},
		{"error 404", nil, []string{"docs/number.md"}},
		{"", []string{"api/x.go"}, []string{"docs/one.md"}},
	} {
		if got := filePaths(Match(files, c.prompt, c.paths)); len(got)+len(c.want) > 0 && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q %q: got %q, want %q", c.prompt, c.paths, got, c.want)
		}
	}
}

func TestPatchPaths(t *testing.T) {
	got := PatchPaths("*** Begin Patch\r\n*** Add File: other.txt\r\n+x\r\n*** Update File: old.ts\r\n*** Move to: backend/new name.ts\r\n@@\r\n-1\r\n+2\r\n*** Delete File: gone.ts\r\n*** End Patch\r\n")
	want := []string{"other.txt", "old.ts", "backend/new name.ts", "gone.ts"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
