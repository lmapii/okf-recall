# okf-recall check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `okf-recall check`, which reports knowledge files the agent will never be shown, or not usefully.

**Architecture:** `internal/recall/check.go` produces findings, reusing the loading code and the pattern matching of the hooks. `check.go` in the main package parses options, prints findings as text or GitHub annotations, and decides the exit code.

**Tech Stack:** Go 1.27.4, `doublestar/v4` (already a dependency). No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-22-check-command-design.md`

## Global Constraints

- `match` and the hooks behave as before, including the wording of their warnings. Existing tests stay unchanged.
- `run` never returns 2. No calls to git or any other program.
- Tests pass on Linux, Windows and macOS.
- Our own CI sets `GITHUB_ACTIONS=true`: every test of the `check` command sets `GITHUB_ACTIONS` and `GITHUB_WORKSPACE` itself with `t.Setenv`.

## Review Focus

- A pattern that matches only a folder (`backend`): warned about, because the hooks only see files (Task 1).
- A pattern starting with `./`: warned about, because it never matches in the hooks either (Task 1).
- A symlinked folder isn't followed and doesn't itself count as a file (Task 1).
- `--root` below the repository root: annotations still point to the right file (Task 2).
- `%` or a line break in a finding: escaped, so GitHub shows it correctly (Task 2).

---

### Task 1: Findings

**Files:**
- Create: `internal/recall/check.go`, `internal/recall/check_test.go`
- Modify: `internal/recall/load.go` (`Load`)

**Interfaces:**
- Produces:
  - `type Finding struct { Path, Message string; Error bool }`. `Path` is relative to root with forward slashes, and empty if the knowledge folder is missing. `Error == false` means warning.
  - `func (f Finding) String() string`: `Path + ": " + Message`, or only `Message` if `Path` is empty.
  - `func Check(root, docs string, ignore []string) []Finding`, sorted by `Path`, otherwise in the order below. `ignore` must hold valid patterns.

- [ ] **Step 1: Write the failing tests** in `check_test.go`, using the existing `write` helper

`TestCheck` creates `backend/api/orders.ts` and these files in `docs/okf`, each with `type: X` unless noted, and compares the whole result of `Check(root, "docs/okf", nil)`:

| File | Header | Expected |
| --- | --- | --- |
| `good.md` | description, tags `[a]`, applies-to `["backend/**/orders*"]` | none |
| `tags.md` | description, tags `[a]` | none |
| `paths.md` | description, applies-to `["backend/**"]` | none |
| `draft.md` | `status: draft`, nothing else | none |
| `e1.md` | no `type` | error `type is missing` |
| `e2.md` | description only | error `never listed: has neither tags nor x-okf-recall-applies-to` |
| `e3.md` | description, tags `[""]`, applies-to `[" "]` | same as `e2.md` |
| `w1.md` | description, applies-to `["gone/**", "backend/**"]` | warning `"gone/**" matches no file` |
| `w2.md` | title, tags `[a]` | warning `no description: the agent sees only the title` |
| `w3.md` | tags `[a]` | warning `no description or title: the agent sees only the path` |
| `w4.md` | description, `tags: a, b` | warning `tag "a, b" contains a comma: write several tags as [a, b]` |

`TestCheckMissingFolder`: exactly one finding, `{Path: "", Message: "knowledge folder docs/okf not found", Error: true}`.

`TestCheckProjectFiles`: one knowledge file with description and a single pattern per case. Project files: `backend/a.ts`, `node_modules/x/n.js`, `backend/node_modules/m.js`, `.git/config`, `dist/out/b.js`.

| Pattern | ignore | Warning? |
| --- | --- | --- |
| `backend/*.ts` | – | no |
| `backend` | – | yes |
| `./backend/**` | – | yes |
| `**/n.js` | – | yes |
| `**/m.js` | – | yes |
| `.git/**` | – | yes |
| `dist/**` | – | no |
| `dist/**` | `dist/**` | yes |
| `dist/**` | `dist` | yes |
| `dist/**` | `other/**`, `{dist,build}/**` | yes |
| `**/b.js` | `**/out/**` | yes |

`TestCheckSymlinkedFolder`: `link` is a symlink to a folder outside root that holds `c.ts`. Patterns `link` and `link/**` both get a warning. Skip the test if `os.Symlink` fails, as on Windows without permission.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test ./internal/recall -run TestCheck`
Expected: FAIL, `undefined: Check`

- [ ] **Step 3: Split `Load`**

Move its body to `func load(root, docs string) ([]File, []Finding)` in `load.go`, with every problem as a `Finding` with `Error: true`. `Load` keeps its signature and turns the findings into strings with `String()`, which gives the same texts as before.

- [ ] **Step 4: Implement `Check` in `check.go`**

Findings per file in this order: never listed, comma tags, dead patterns, description. Skip blank tags and patterns.

For dead patterns, walk `os.DirFS(root)` once with `fs.WalkDir` and cross off patterns as they match, using `doublestar.MatchUnvalidated` as in `appliesTo`. Stop when none are left. Return `fs.SkipDir` for folders named `.git` or `node_modules` and for folders matching an ignore pattern, and skip files matching one. For symlinks, use `fs.Stat` and skip those that lead to a folder or nowhere. Continue past folders that can't be read.

- [ ] **Step 5: Run all tests**

Run: `go test ./... && golangci-lint run ./...`
Expected: PASS, no lint findings

- [ ] **Step 6: Commit**

```bash
git add internal/recall docs/superpowers
git commit -m "feat: find knowledge files that are never listed"
```

### Task 2: Command

**Files:**
- Create: `check.go`, `check_test.go`
- Modify: `main.go` (`usage`, `run`, `options`, `parse`, `match`, `hook`)

**Interfaces:**
- Consumes: `recall.Check`, `recall.Finding`, `recall.RelPath(root, base, p string) (string, bool)`
- Produces: `func check(args []string, stdout io.Writer) (failed bool, err error)`

- [ ] **Step 1: Write the failing tests** in `check_test.go`

A helper calls `run([]string{"check", "--root", root, "--docs", "docs/okf", ...})`. `writeDoc` writes one file to `docs/okf`; the header always has `type: X`.

`TestCheckCommand`, with `GITHUB_ACTIONS` and `GITHUB_WORKSPACE` empty:

| Situation | Arguments | Exit code | Standard output |
| --- | --- | --- | --- |
| Only good files | – | 0 | empty |
| `b.md`: description, applies-to `["backend/**"]`, no backend | – | 0 | `docs/okf/b.md: warning: "backend/**" matches no file\n` |
| same | `--strict` | 1 | same |
| `a.md`: description only | – | 1 | `docs/okf/a.md: error: never listed: has neither tags nor x-okf-recall-applies-to\n` |
| No knowledge folder | – | 1 | `error: knowledge folder docs/okf not found\n` |
| `b.md` as above, `backend/x.ts` exists | `--ignore other/** --ignore backend/** --strict` | 1 | the warning |
| Good files | `--ignore [` | 1 | empty; standard error names the pattern |
| Good files | `--max 3` | 1 | empty; standard error not empty |
| Good files | `-h` | 0 | `usage` |

`TestCheckAnnotations`, with `GITHUB_ACTIONS=true`:

- `GITHUB_WORKSPACE=root`, `a.md` as above: `::error file=docs/okf/a.md::docs/okf/a.md: never listed: has neither tags nor x-okf-recall-applies-to\n`
- `b.md` as above: starts with `::warning file=docs/okf/b.md::`
- `GITHUB_WORKSPACE` is the parent folder of root, root's folder is called `app`: `file=app/docs/okf/a.md`
- No knowledge folder: `::error::knowledge folder docs/okf not found\n`
- Pattern `100%/**` without matches: the message contains `100%25/**`

`TestAnnotationEscaping`: `escape("a%b\r\nc", false) == "a%25b%0D%0Ac"` and `escape("a:b,c", true) == "a%3Ab%2Cc"`.

- [ ] **Step 2: Run the tests to see them fail**

Run: `go test . -run 'TestCheck|TestAnnotation'`
Expected: FAIL, `undefined: escape`

- [ ] **Step 3: Implement**

- In `main.go`, move the `--max` flag from `parse` and `options` to `match` and `hook`, default 5 as before, so `check` doesn't accept it.
- `check` registers `--strict` with `fs.Bool` and `--ignore` with `fs.Func`, which rejects patterns failing `doublestar.ValidatePattern`.
- `failed` is true for any error, or any finding with `--strict`. `run` returns 1 if `failed` or on `err`, printing `err` like `match` does.
- `func escape(s string, property bool) string`: `%`, `\r`, `\n`; for properties also `:` and `,`. Replace `%` first, or use one `strings.NewReplacer`.
- The annotation's `file` is the path relative to `GITHUB_WORKSPACE`; if that is empty or `RelPath` fails, use `Finding.Path`. The message repeats the path, because GitHub's log doesn't show `file`.
- Add to `usage`: `  okf-recall check --docs DIR [--root DIR] [--strict] [--ignore PATTERN]...`

- [ ] **Step 4: Run all tests**

Run: `go test ./... && golangci-lint run ./... && go mod tidy -diff`
Expected: PASS, no output from the last two apart from `0 issues.`

- [ ] **Step 5: Commit**

```bash
git add main.go check.go check_test.go
git commit -m "feat: add check command"
```

### Task 3: README

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Add a section "Checking your files"** after "When a file is listed"

Contents: what `check` is for; the findings and levels from the spec's table; that no matches is only a warning because the code may not exist yet, and `--strict` changes that; `.git` and `node_modules` are skipped, `--ignore` skips more, can be repeated, and patterns need quotes; exit codes 0 and 1. CI example:

```yaml
- uses: actions/checkout@v7
- uses: actions/setup-go@v7
  with:
    go-version: stable
- run: |
    go install github.com/lmapii/okf-recall@latest
    okf-recall check --docs docs/okf
```

- [ ] **Step 2: Update existing sections**

- "What it is not": `check` covers only what okf-recall uses, not the OKF specification.
- "Writing knowledge files": link "Set at least one" to the new section.
- "What else you need": general validation is optional. Suggest the okf-skills Action (`uses: ekar-is/okf-skills@v1`, `with: bundle: docs/okf`) and mention OKF's `validate.py` as the alternative. Remove the claim that nothing checks path patterns.
- "Commands": add the `check` line exactly as in `usage`.

- [ ] **Step 3: Verify against the program**

In a temporary folder, create the quick start's file and run `go run . check --root <folder> --docs docs/okf`.
Expected: exit code 0 and one warning, `"backend/**/orders*" matches no file`. Create `backend/api/orders.ts` and run it again: no output.

- [ ] **Step 4: Commit**

```bash
git add README.md
git commit -m "docs: describe the check command"
```
