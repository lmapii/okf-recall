# Contributing

## Building and testing

You need Go, in the version given in `go.mod`, and [golangci-lint](https://golangci-lint.run). The dev container in `.devcontainer/` has both.

```
go test ./...
golangci-lint run ./...
go mod tidy -diff
```

To try your changes, use `go run .` in place of `okf-recall`:

```
go run . match --root <project> --docs docs/okf --prompt "Add a new order state"
```

Changes go to `main` through a pull request. GitHub runs these checks there, with the tests on Linux, Windows and macOS. If the macOS job is cancelled after 15 minutes without having started, GitHub had no machine free: re-run it.

## Releasing

Push a version tag from `main`:

```
git switch main && git pull
git tag v0.1.0
git push origin v0.1.0
```

GitHub runs all checks again, then publishes the release. A tag such as `v0.1.0-rc.1` makes a pre-release.

## Publishing the dev container Feature

The [Feature](https://containers.dev/implementors/features/) in `features/` is only an installer: it downloads okf-recall from the releases page while a container is being built. **A new okf-recall release needs no change here.** Containers without a pinned version get it the next time they are built without cache.

Publish the Feature only when its own files in `features/src/` change:

1. Raise `version` in `features/src/okf-recall/devcontainer-feature.json`. This is the installer's version, not okf-recall's.
2. Merge the change to `main`.
3. On GitHub, under Actions, start the "Dev container Feature" workflow on `main`.
