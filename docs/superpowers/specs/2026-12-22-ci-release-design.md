# CI and releases: design

## Intent

Teammates on Windows, macOS and Linux can download one program file and trust
that it was tested. Every pull request and every merge to `main` is checked.
Releasing is one deliberate step: pushing a version tag.

## Approaches

| Approach | Trade-off |
| --- | --- |
| **Pushed tag `vX.Y.Z` (picked)** | Simple; the version number is chosen by hand |
| Bot-maintained release PR | Automatic versions and changelog, but needs a commit naming convention and another bot |

To build the release files (builder's call): GoReleaser, rather than a
hand-written script. It covers archives, checksums, release notes and upload in
one short config file, and the same build can be tried locally and on pull
requests without publishing.

## Checks: `.github/workflows/ci.yml`

Runs on pull requests, on pushes to `main`, and when called by the release
workflow. Read-only permissions. The Go version comes from `go.mod`.

- **test:** `go test ./...` on Linux, Windows and macOS. On Linux with the race
  detector, because hooks can run in parallel.
- **lint:** `golangci-lint` including `gofmt`, and `go mod tidy -diff`.
- **build:** validates the GoReleaser config and builds all release files
  without publishing, so a broken release shows up in the pull request.

The 7 existing `errcheck` findings are resolved so that CI starts green:
failed writes to stdout/stderr are excluded in the linter config, the other two
are ignored explicitly in the code. Behavior doesn't change.

## Release: `.github/workflows/release.yml`

Runs when a tag starting with `v` is pushed.

1. Runs all the checks above on the tagged commit.
2. Stops if that commit is not on `main`.
3. Publishes a GitHub release with generated notes and `checksums.txt`.

- Targets: Linux, macOS and Windows, each for amd64 and arm64. `.zip` for
  Windows, `.tar.gz` for the others.
- Tags such as `v0.1.0-rc.1` are published as pre-releases.
- Only the publishing job may write to the repo.

## Changes to the tool and docs

- `okf-recall --version` prints the version. It is read from the build info Go
  embeds, so it works for downloads and for `go install`. Covered by a test.
- README: installing from a download, the unsigned-program warning, and how to
  make a release.
- MIT license in `LICENSE`, also included in every release archive.
- Actions are pinned to exact commits; Dependabot proposes updates to actions
  and Go modules monthly.

## Not included

- Code signing, Homebrew, Scoop, container images.

## Done by hand on GitHub

- Push `main` first, if it isn't there yet.
- Make the checks required for merging into `main`, after their first run.

## Left to the builder

Exact action versions, job names, archive names, and fixing any test that
turns out to fail on Windows or macOS.
