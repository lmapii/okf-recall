# Config File Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let `match`, `hook` and `check` take their project settings from `.okf-recall.yaml` when `--docs` is not given.

**Architecture:** `parse` in `main.go` already handles the shared options of all commands. It decides between options and file, so the commands only see the result. Reading the file goes into a new `config.go` in the main package. `internal/` doesn't change.

**Tech Stack:** Go 1.27.4, `go.yaml.in/yaml/v4` (already a dependency). No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-22-config-file-design.md`

## Global Constraints

- Calls with `--docs` behave as before. Existing tests stay unchanged.
- The file is `.okf-recall.yaml` in `--root`, nowhere else.
- `run` never returns 2. The hook always exits with 0.
- Tests pass on Linux, Windows and macOS.
- Tests of `check` set `GITHUB_ACTIONS` and `GITHUB_WORKSPACE` themselves with `t.Setenv`.

## Review Focus

All are pinned by tests in Task 2.

- `--docs ""` from an unset CI variable: an error, not a silent switch to the file.
- `--max 5` without `--docs`: an error, even though 5 is the default.
- Unquoted `- **/generated/**`: an error, not a pattern that is silently lost.
- Broken file, but `--docs` given: the file is not read.
- `dist/` and `./dist/**` in the file: work as they do with `--ignore`.

---

### Task 1: Missing tests

These cover existing behavior, so they pass at once. Prove that each can fail by breaking the code briefly.

**Files:**
- Test: `main_test.go`, `check_test.go`

- [ ] **Step 1: Add `TestMatchDefaultMax` to `main_test.go`**

Use `setup`, then `writeDoc` to add `m1.md` to `m6.md`, each with `description: D` and `tags: [many]`. Run `match --prompt many` with `--root` and `--docs`. Assert exit code 0, that the output contains `- docs/okf/mN.md [X]: D` for N = 1 to 5, and that it contains `docs/okf/m6.md` but not `docs/okf/m6.md [X]`.

- [ ] **Step 2: Add a comma case to `TestCheckAnnotations`**

Add `writeDoc(t, root, "a,b.md", never)`. In `want`, this line comes first, because `,` sorts before `.`:

```go
"::error file=docs/okf/a%2Cb.md::docs/okf/a,b.md: " + neverText
```

The "root below the workspace" assertion then expects the prefix `::error file=app/docs/okf/a%2Cb.md::docs/okf/a,b.md: `.

- [ ] **Step 3: Run `go test ./...`.** Expected: PASS

- [ ] **Step 4: Prove the tests**

Change the default in `maxFlag` to 6: `TestMatchDefaultMax` fails. Change `escape(file, true)` in `annotation` to `false`: `TestCheckAnnotations` fails. Undo both.

- [ ] **Step 5: Commit** as `test: cover the default of --max and commas in annotations`

### Task 2: Read the file

**Files:**
- Create: `config.go`, `config_test.go`
- Modify: `main.go` (`usage`, `options`, `maxFlag`, `parse`, `match`, `hook`), `check.go` (`check`)

**Interfaces:**
- `const configFile = ".okf-recall.yaml"` and `const defaultMax = 5`
- `type options struct { root, docs string; max int; ignore []string }`
- `func maxFlag(fs *flag.FlagSet, o *options)` and `func ignoreFlag(fs *flag.FlagSet, o *options)` register the options that only some commands have.
- `func parse(fs *flag.FlagSet, o *options, args []string) error` fills `o` from the options or the file.
- `func ignorePattern(p string) (string, error)` holds the checks and cleanup now inside `check`'s `--ignore` function.
- `func readConfig(o *options) error` reads the file in `o.root` and sets `docs`, `max` and `ignore`.

- [ ] **Step 1: Write the failing tests in `config_test.go`**

`TestConfigCheck`, a table run through `run` with `check --root <root>`. Each root has `docs/okf/b.md` with header `backend` and the file `backend/x.ts`, so there is no finding unless `backend` is ignored. `backendLine` in the output proves that the pattern was used.

| Config | Extra options | Code | stdout | stderr contains |
| --- | --- | --- | --- | --- |
| `docs: docs/okf` | – | 0 | empty | – |
| `docs: docs/okf`, `max: 3`, `ignore: ["other/**", "backend/**"]` | – | 0 | `backendLine` | – |
| `ignore: [backend/]` with `docs` | – | 0 | `backendLine` | – |
| `ignore: [./backend/**]` with `docs` | – | 0 | `backendLine` | – |
| `ignore: ["backend/**"]` with `docs` | `--strict` | 1 | `backendLine` | – |
| `ignore: ["backend/**"]` with `docs` | `--docs docs/okf` | 0 | empty | – |
| `docs: [` | `--docs docs/okf` | 0 | empty | – |
| `docs: docs/okf` | `--ignore x` | 1 | empty | `--ignore` |
| `docs: docs/okf` | `--docs ""` | 1 | empty | `--docs` |
| no file | – | 1 | empty | `--docs` and `.okf-recall.yaml` |
| empty file | – | 1 | empty | `.okf-recall.yaml` |
| `max: 3` | – | 1 | empty | `docs is missing` |
| `docs: docs/okf`, `ignores: [x]` | – | 1 | empty | `ignores` |
| `docs: docs/okf`, `max: many` | – | 1 | empty | `many` |
| `docs: docs/okf`, unquoted `- **/x` below `ignore:` | – | 1 | empty | `.okf-recall.yaml` |
| `ignore: ["["]` with `docs` | – | 1 | empty | `"["` |
| `ignore: [/backend]` with `docs` | – | 1 | empty | `"/backend"` |

Rows with code 0 or `--strict` also expect empty stderr. Every error is one line.

`TestConfigMatch`, with `setup` and two more files that have tag `order state`:
- `docs: docs/okf` lists all three with a description.
- With `max: 1`, only one has a description.
- `--max 5` without `--docs` exits with 1, and stderr contains `--max`.

`TestConfigHook`, with `setup` and the event `{"hook_event_name":"UserPromptSubmit","session_id":"s","prompt":"order state"}`:
- `docs: docs/okf`: exit 0, stdout contains `docs/okf/states.md`.
- `docs: docs/okf`, `nonsense: 1`: exit 0, stdout contains `"systemMessage"` and `nonsense`, stderr is empty.

- [ ] **Step 2: Run `go test ./...`.** Expected: the new tests FAIL with `--docs is required`

- [ ] **Step 3: Implement `readConfig` and `ignorePattern` in `config.go`**

- Decode with `yaml.Load(data, &c, yaml.WithKnownFields())`. This already rejects unknown and duplicate keys, wrong types, empty files and several documents. Set `max` to `defaultMax` before decoding, so that `max: 0` stays 0.
- No file: `no --docs given, and no .okf-recall.yaml in <root>`.
- Other errors start with `.okf-recall.yaml: `. Library errors can span lines, so join them with `strings.Join(strings.Fields(msg), " ")`.
- An invalid pattern is named with `%q`, followed by the message from `ignorePattern`.

- [ ] **Step 4: Change `parse` and the commands**

After `fs.Parse` and the check for extra arguments, make `o.root` absolute. Then use `fs.Visit` to see which options were given, as values can't tell `--max 5` from the default:
- `--docs` given: an error if it is empty, otherwise done.
- `--max` or `--ignore` given: `--max needs --docs; without --docs, set max in .okf-recall.yaml`, likewise for `ignore`.
- Otherwise: `readConfig(o)`.

In `usage`, show `[--docs DIR]` for the three commands, and add at the end:

```
Without --docs, the settings docs, max and ignore come from .okf-recall.yaml in --root.
```

- [ ] **Step 5: Run `go test ./...`, `golangci-lint run ./...` and `go mod tidy -diff`.** Expected: PASS, no findings, no diff

- [ ] **Step 6: Commit** as `feat: read settings from .okf-recall.yaml`

### Task 3: README

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Add a section "Config file" before "Checking your files"**

Show the example file from the spec. State the rule: with `--docs` the file is not used, without it the settings come from the file, and the two can't be mixed. Mention that patterns starting with `*` need quotes, and that a mistake in the file is an error, in the hooks a warning.

- [ ] **Step 2: Update the other places**

- "Claude Code": remove `"--docs", "docs/okf"` from the three hooks. Say that they need `.okf-recall.yaml`, or `--docs` in each hook instead.
- "Checking your files": after the `--ignore` example, say that a longer list fits better in the config file. In the CI example, say that `--docs` can be left out with a config file.
- `--max` under the matching rules: add `max` in the config file.
- "Commands": same text as `usage`, followed by a table of all options. It replaces the paragraph about `--root`, `--max` and `--session`, and is the only full list; the "Config file" section links to it.

| Option | Commands | In the config file | Meaning |
| --- | --- | --- | --- |
| `--docs DIR` | all | `docs` | Knowledge folder, relative to `--root`. Without it, the config file is used |
| `--max N` | `match`, `hook` | `max` | How many files are listed with a description (default 5); the rest by path only |
| `--ignore PATTERN` | `check` | `ignore` (a list) | Files to leave out when looking for patterns without matches; can be repeated |
| `--root DIR` | all | – | Project folder, also where the config file is (default: current folder) |
| `--strict` | `check` | – | Warnings also lead to exit code 1 |
| `--prompt TEXT`, `--file PATH` | `match` | – | What to find knowledge files for; at least one is needed |
| `--session ID` | `match` | – | List each file only once per ID |

- [ ] **Step 3: Try it**

In a temporary folder with the example file and one knowledge file, run `check`, `match`, and one hook command exactly as in the README, using a built binary. Expected: `check` reports nothing for a good file, the others list it.

- [ ] **Step 4: Commit** as `docs: describe the config file`, together with the spec and this plan if they aren't committed yet
