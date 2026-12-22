# okf-recall check: design

Date: 2026-12-22. Status: approved.

## Why

okf-recall is only as good as the headers of the knowledge files. Today nobody notices a file that can never be listed, or a path pattern that stopped matching after a rename. `okf-recall check` reports these, for people and in CI.

## Goals and limits

- Report what only okf-recall knows about. General OKF rules, such as broken links, are left to existing validators.
- Stay part of the one Go program: nothing else to install, no Python, no git.
- `match` and the hooks behave as before.
- No false alarms for knowledge about code that doesn't exist yet.

## Command

```
okf-recall check --docs DIR [--root DIR] [--strict] [--ignore PATTERN]...
```

`--docs` and `--root` work as in `match`. `--max` is not accepted.

### Findings

| Finding | Level |
| --- | --- |
| Knowledge folder missing | Error |
| File can't be used: unreadable header, no `type`, unknown `status`, invalid path pattern (all reported by `Load` today) | Error |
| Header after blank lines instead of on the first line (`match` and the hooks stay silent) | Error |
| Stable file with neither `tags` nor `x-okf-recall-applies-to`: never listed | Error |
| Path pattern matches no file in the project | Warning |
| No `description` | Warning |
| Tag contains a comma, as in `tags: a, b`: OKF reads this as one tag | Warning |

`tags` and `x-okf-recall-applies-to` are each optional; only a file with neither is an error. Blank entries count as missing. Drafts and deprecated files are never listed on purpose, so only the "can't be used" errors apply to them.

### Which files count for patterns

All files on disk below `--root`, matched with the same code as in the hooks.

- `.git` and `node_modules` are always skipped, at any depth.
- `--ignore` skips more. It can be repeated and uses the same pattern style as `x-okf-recall-applies-to`, starting at `--root`. A pattern that matches a folder skips everything in it. A leading `./` and a trailing `/` are dropped. An invalid pattern or a leading `/` is a usage error.
- `--ignore` affects only this search, not which knowledge files are read.
- Symlinked folders are not followed.

### Output and exit code

One line per finding on standard output, nothing if there are none:

```
docs/okf/a.md: error: never listed: has neither tags nor x-okf-recall-applies-to
docs/okf/b.md: warning: "backend/**" matches no file
```

If `GITHUB_ACTIONS` is `true`, findings are printed as GitHub workflow commands (`::error file=...::...`) instead, so that they appear on the pull request. File paths are then relative to `GITHUB_WORKSPACE`. GitHub limits how many it shows per step; the log has all of them.

Exit code 1 for any error, for any warning with `--strict`, and for wrong usage. Otherwise 0. Never 2, as for the other commands.

## Approaches

Relation to other tools:

- **Side by side with a general validator (chosen).** No dependency.
- **Call `okfcli/okf` from `check`.** Ties us to its output. It follows OKF v0.2 and stops at the first unusable file.
- **Use its code as a library.** Not possible, its packages are internal.

Finding the project's files:

- **Look at the disk (chosen).** Matches what the hooks do. Leftover build output can hide a dead pattern; `--ignore` solves that.
- **Ask git for its files.** Leaves out build output by itself, but gives false warnings for several repos in one workspace, submodules and ignored files, and git can refuse to run in containers.

A pattern without matches:

- **Warning, error with `--strict` (chosen).** Knowledge can be written before the code, for example when there is no backend yet.
- **Always an error.** Would forbid that.

## README

- Document `check` with a CI example, and update "What it is not", "What else you need" and "Commands".
- Suggest the [okf-skills](https://github.com/ekar-is/okf-skills) GitHub Action as an optional extra for general OKF rules. It follows v0.3 and is one workflow step. OKF's own `validate.py` was more accurate on our sample files, but has to be copied into the project and needs PyYAML.

## Not included

- **Config file.** Would mainly save repeating `--docs` in the hooks and CI, so it should cover all commands. Possible as a separate change; it would reverse the original decision against one.
- **Very common tags.** Hard to define.

## Left to the builder

How the code is split, and the exact wording of messages. Build test first and reuse `Load`.
