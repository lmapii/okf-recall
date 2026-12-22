# CI and Releases Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Check every pull request and merge to `main`, and publish tested binaries when a version tag is pushed.

**Architecture:** `ci.yml` holds all checks and is callable. `release.yml` calls it, then publishes with GoReleaser. The version comes from Go's embedded build info, with no linker flags.

**Tech Stack:** Go 1.27.4, GitHub Actions, golangci-lint v2.15.0 (as in the dev container), GoReleaser v2.20.6

**Spec:** `docs/superpowers/specs/2026-12-22-ci-release-design.md`

## Global Constraints

- Targets: linux, darwin, windows, each amd64 and arm64; `.zip` for Windows, `.tar.gz` otherwise; `CGO_ENABLED=0`.
- Workflows have `contents: read`; only the publishing job has `contents: write`.
- The Go version is read from `go.mod`, never repeated in a workflow.
- `run` never returns exit code 2. Matching and hook behavior don't change, apart from the list's first line (Task 1).
- Actions are pinned to these commits, with the version as a comment:
  - `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`
  - `actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0`
  - `golangci/golangci-lint-action@7ea8a6a1a5d2fe712d3dd4b2c555144a110eb5b6 # v10.0.0`
  - `goreleaser/goreleaser-action@a4f02ab5355a589de60d917a659ce617ed19b3de # v7.3.0`

## Review Focus

- The binary has no embedded version: `--version` still prints something and exits 0 (Task 1).
- A tagged build reports exactly its tag, without `+dirty` (Task 3, step 4).
- A tag on a commit outside `main`: nothing is published (Task 3, step 4).
- `v0.1.0` tagged on the same commit as `v0.1.0-rc.1`: reports `v0.1.0` (Task 3, step 4).
- The tests' first real run on Windows and macOS: can only be seen on GitHub (After the plan).

---

### Task 1: `--version` and the list's wording

**Files:** Modify `main.go`, `main_test.go`, `README.md`, `internal/recall/match.go:85`, `internal/recall/recall_test.go:186`

**Interfaces:** Produces `func versionOf(info *debug.BuildInfo, ok bool) string` and the command `okf-recall --version`, which prints `okf-recall <version>`.

- [ ] **Step 1: Write the failing test** in `main_test.go`

```go
func TestVersion(t *testing.T) {
	tagged := &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}
	if v := versionOf(tagged, true); v != "v1.2.3" {
		t.Errorf("tagged: %q", v)
	}
	if v := versionOf(nil, false); v != "unknown" {
		t.Errorf("no build info: %q", v)
	}
	if v := versionOf(&debug.BuildInfo{}, true); v != "unknown" {
		t.Errorf("empty version: %q", v)
	}
	var o, e strings.Builder
	code := run([]string{"--version"}, nil, &o, &e)
	if code != 0 || !strings.HasPrefix(o.String(), "okf-recall ") || !strings.HasSuffix(o.String(), "\n") || e.Len() > 0 {
		t.Errorf("command: %d, %q, %q", code, o.String(), e.String())
	}
}
```

- [ ] **Step 2:** `go test -run TestVersion .` fails with `undefined: versionOf`.
- [ ] **Step 3: Implement** `versionOf` and handle `--version` as first argument in `run`, using `debug.ReadBuildInfo()`. Add `okf-recall --version` to `usage` and to the README's command list.
- [ ] **Step 4:** `go test ./...` passes.
- [ ] **Step 5: Commit** `feat: add --version`
- [ ] **Step 6: Wording.** The list starts with `Relevant knowledge. Open what applies to your task before continuing.`, as the README already shows. Change the expectation in `TestFormat` first, see it fail, then change `Format`. Commit `fix: say "knowledge" instead of "team knowledge"`

### Task 2: Checks on pull requests and `main`

**Files:** Create `.github/workflows/ci.yml`, `.github/dependabot.yml`, `.golangci.yml`, `.goreleaser.yaml`, `LICENSE`. Modify `.gitignore`, `internal/recall/session.go:44,94`

**Interfaces:** Produces the callable workflow `./.github/workflows/ci.yml` and the GoReleaser config used by Task 3.

- [ ] **Step 1: Lint.** `.golangci.yml`: version 2, default linters, `gofmt` as formatter, `errcheck.exclude-functions` with `fmt.Fprint` and `fmt.Fprintln`. In `session.go`, assign the results of `os.RemoveAll` and `f.Close` to `_`. `golangci-lint run ./...` reports 0 issues.
- [ ] **Step 2: License.** Standard MIT text, `Copyright (c) 2026 Martin Lampacher`.
- [ ] **Step 3: GoReleaser.** Add `dist/` to `.gitignore`. In `.goreleaser.yaml`:
  - `version: 2`, targets as in Global Constraints, `-trimpath`, `ldflags: -s -w`, `mod_timestamp: "{{ .CommitTimestamp }}"`
  - archives named `okf-recall_{{ .Version }}_{{ .Os }}_{{ .Arch }}`, containing `LICENSE` and `README.md`
  - `checksums.txt`, `changelog.use: github-native`, `release.prerelease: auto`
- [ ] **Step 4: Try it.** `go run github.com/goreleaser/goreleaser/v2@v2.20.6 check`, then the same with `release --snapshot --clean`. Expect 6 archives and `checksums.txt` in `dist/`, `LICENSE` inside each archive, and the linux binary for this machine to run `--version`.
- [ ] **Step 5: `ci.yml`.** Triggers: `pull_request`, `push` to `main`, `workflow_call`. Jobs:
  - `test`: matrix `ubuntu-latest`, `windows-latest`, `macos-latest`, `fail-fast: false`; `go test ./...`, with `-race` on Ubuntu only
  - `lint`: `go mod tidy -diff`, then golangci-lint `v2.15.0`
  - `build`: checkout with `fetch-depth: 0`, GoReleaser `v2.20.6` with `check`, then `release --snapshot --clean`
- [ ] **Step 6: `dependabot.yml`.** Monthly updates for `github-actions` and `gomod`.
- [ ] **Step 7: Verify.** `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12` prints nothing; `go test ./...` and `go mod tidy -diff` pass.
- [ ] **Step 8: Commit** `ci: check pull requests and main`

### Task 3: Release on a version tag

**Files:** Create `.github/workflows/release.yml`. Modify `README.md`

**Interfaces:** Consumes `ci.yml` and `.goreleaser.yaml` from Task 2, `--version` from Task 1.

- [ ] **Step 1: `release.yml`.** Trigger: `push` of tags `v*`. Jobs:
  - `checks`: `uses: ./.github/workflows/ci.yml`
  - `publish`: `needs: checks`, `contents: write`, checkout with `fetch-depth: 0`. First `git merge-base --is-ancestor "$GITHUB_SHA" origin/main`, failing with the message `<tag> is not on main`. Then GoReleaser `v2.20.6` with `release --clean` and `GITHUB_TOKEN`.
- [ ] **Step 2: README.**
  - Install: download from the releases page, unpack, put it on the `PATH`; or `go install`. The programs aren't signed, so Windows and macOS may warn or block the first start.
  - Releasing: `git switch main && git pull`, `git tag v0.1.0`, `git push origin v0.1.0`; a tag such as `v0.1.0-rc.1` makes a pre-release.
  - License: MIT.
- [ ] **Step 3:** actionlint prints nothing.
- [ ] **Step 4: Rehearse in a throwaway clone** in the scratchpad, never pushing:
  - Tag a commit `v0.1.0-rc.1`, build with `release --clean --skip=publish`: the binary reports `v0.1.0-rc.1`.
  - Add `v0.1.0` on the same commit, set `GORELEASER_CURRENT_TAG=v0.1.0`, build again: it reports `v0.1.0`.
  - The ancestor check succeeds for a commit on `main` and fails for one on another branch.
  - If `github-native` notes need a token locally, add `--skip` or a dummy token only to the rehearsal command, not to the config.
- [ ] **Step 5: Commit** `ci: publish releases from version tags`

---

## After the plan

These need GitHub and the maintainer's go-ahead:

1. Push `main` (the remote is still empty), then `feature/ci`, and open a pull request.
2. Fix whatever the first Windows and macOS runs turn up.
3. Make the checks required for `main`.
4. After merging, tag `v0.1.0-rc.1` as a trial release, and try a download on a team machine.
