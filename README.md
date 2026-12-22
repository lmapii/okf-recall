# okf-recall

Points a coding agent to relevant knowledge. When a prompt or an opened code file matches the header of a knowledge file, okf-recall adds one short list to the agent's context, and the agent decides what to open:

```
Relevant knowledge. Open what applies to your task before continuing.

- docs/okf/backend/order-states.md [Reference]: What each order state means. Read when changing order handling.
```

It never inserts file contents and never blocks anything.

## Install

Download the archive for your system from the [releases page](https://github.com/lmapii/okf-recall/releases), unpack it and put `okf-recall` in a folder on your `PATH`. The programs aren't signed, so Windows and macOS may warn about the first start or block it.

Or, with Go installed:

```
go install github.com/lmapii/okf-recall@latest
```

## Knowledge files

One topic per Markdown file, anywhere below the knowledge folder:

```markdown
---
type: Reference
title: Order states
description: What each order state means. Read when changing order handling.
tags: [order state, order status]
status: stable
x-okf-recall-applies-to: ["backend/**/orders*"]
---
```

- `type` is required. `status` is `draft`, `stable` (default) or `deprecated`; only `stable` files are listed.
- `tags` are matched against the prompt: whole words, ignoring case, optional plural "s".
- `x-okf-recall-applies-to` is matched against files the agent opens or the prompt names. Patterns start at the workspace root; `*` stays within one folder level, `**` covers any depth.
- `index.md`, `log.md` and files without a header are ignored. Unusable headers cause a warning.

## Commands

```
okf-recall match --docs DIR [--prompt TEXT] [--file PATH] [--root DIR] [--max N] [--session ID]
okf-recall hook claude-code --docs DIR [--root DIR] [--max N]
okf-recall --version
```

`--root` defaults to the current folder. `--max` (default 5) limits how many files are listed with a description; the rest are listed by path. `--session` makes `match` list each file only once per ID.

What was already listed is remembered in `okf-recall` in the user's cache folder, for up to 30 days.

## Claude Code

Add to the project's `.claude/settings.json`:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      { "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}", "--docs", "docs/okf"] }] }
    ],
    "PostToolUse": [
      { "matcher": "Read|Edit|Write", "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}", "--docs", "docs/okf"] }] }
    ],
    "SessionStart": [
      { "matcher": "compact", "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}", "--docs", "docs/okf"] }] }
    ]
  }
}
```

Observed with Claude Code 2.1.355 on Linux:

- Start Claude Code in the workspace root. In a subfolder it doesn't load these hooks.
- If okf-recall isn't installed, each hook reports a non-blocking error and work continues.
- Files the agent only sees in search results or through shell commands don't trigger a list.

## Releasing

Push a version tag from `main`:

```
git switch main && git pull
git tag v0.1.0
git push origin v0.1.0
```

GitHub runs all checks again, then publishes the release. A tag such as `v0.1.0-rc.1` makes a pre-release.

## License

[MIT](LICENSE)
