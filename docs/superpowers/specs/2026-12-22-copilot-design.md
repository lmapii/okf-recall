# GitHub Copilot support: design

Date: 2026-12-22. Status: approved.

## Why

okf-recall only works by itself in Claude Code. Copilot users have to rely on the agent remembering to run `okf-recall match`.

## Goals and limits

- The same behaviour as in Claude Code, for Copilot CLI and VS Code: a list on prompts and on opened or edited files, each file once per session, again after compaction.
- Existing Claude Code setups don't change.
- Never blocks the agent, and never exits with 2.
- The README gets shorter: details for each agent move to their own file.
- Not included: the Copilot cloud agent, Codex, and a skill to run okf-recall on request.

## What Copilot does

Recorded with Copilot CLI 1.0.129 on Linux, offline, with a scripted model:

| Topic | Observed |
| --- | --- |
| Input | `sessionId`, `cwd`, then `prompt`, or `toolName` and `toolArgs`, or `trigger` for `preCompact`. The event has no name |
| Output | `{"additionalContext": "..."}` reaches the model for `userPromptSubmitted` and `postToolUse`. Claude Code's nested format and `systemMessage` have no visible effect |
| `view`, `edit`, `create` | `toolArgs` is an object with `path` |
| `apply_patch` | Offered instead of `edit` and `create` when the model is set to GPT. `toolArgs` is the patch as a string, with one or more files |
| Matcher | Works for `postToolUse` |
| Folder | Hooks run in the repo's root folder, even if Copilot starts in a subfolder. `cwd` is the folder it was started in |
| Trust | Repo hooks are skipped until the folder is trusted |
| `.claude/settings.json` | Its hooks run too, but without `args`. Our Claude Code setup therefore only calls `okf-recall`, which exits with 1. This is logged, not shown |

GitHub's documentation says that the output of `userPromptSubmitted` is dropped. It wasn't, but this may differ in other versions.

## Approaches

- **Separate `hook copilot` with its own hook file (chosen).** Each agent can change without affecting the other. In projects that use both, Copilot still makes the failing Claude Code call.
- **One setup in `.claude/settings.json` for both.** No failing call, but existing users would have to rewrite their hooks without `args`, and it depends on Copilot imitating Claude Code.

## The command

```
okf-recall hook copilot [--docs DIR] [--root DIR] [--max N]
```

It follows the same rules as `hook claude-code`, including the config file. Setup is one file, `.github/hooks/okf-recall.json`:

```json
{
  "version": 1,
  "hooks": {
    "userPromptSubmitted": [
      { "type": "command", "command": "okf-recall hook copilot" }
    ],
    "postToolUse": [
      { "type": "command", "command": "okf-recall hook copilot",
        "matcher": "view|edit|create|apply_patch" }
    ],
    "preCompact": [
      { "type": "command", "command": "okf-recall hook copilot" }
    ]
  }
}
```

- The event is recognized by its fields. Anything unknown is ignored.
- Relative paths in prompts and patches start at `cwd`.
- From a patch, all added, updated, deleted and moved files count.
- `preCompact` lets files be listed again.
- **Warnings** go into `additionalContext`, once per session, marked as a message for the user. Copilot has no confirmed way to show them directly, and a broken config file must not go unnoticed.

The adapter gets its own package next to `internal/claudecode`. What both need is shared, not copied.

## Documentation

- `docs/claude-code.md`: the current README section, moved.
- `docs/copilot.md`: setup, tested version, and limitations:
  - The folder has to be trusted.
  - For a new file, the list arrives after it was written.
  - Files seen only in search results or through shell commands don't trigger a list.
  - The failing call if the project also has the Claude Code hooks.
  - The cloud agent is untested.
- README: a short list of supported agents with links, the `match` fallback for others, and the new command. The quick start and container sections link to the new files.

## Testing

- Unit tests use the recorded events, with shortened paths.
- Before release, the finished hook runs in the real CLI against the scripted model: prompt, view, edit, patch, compaction.
- Not testable here, so the docs say so until someone has tried it: VS Code, and subagents. The SDK's type comments say that subagents have their own session ID, which would give them their own list, as in Claude Code.

## Left to the builder

How the shared code is split, the wording of messages, and the exact README text.
