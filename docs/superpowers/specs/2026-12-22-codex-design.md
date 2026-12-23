# Codex support: design

Date: 2026-12-22. Status: approved.

## Why

After Claude Code and GitHub Copilot, Codex is the third agent that should get lists without being told to run `okf-recall match`. It was part of the original request.

## Goals and limits

- The same behaviour as in Claude Code: a list on prompts and on opened or edited files, each file once per session and subagent, again after compaction.
- Setups for Claude Code and Copilot don't change.
- Never blocks the agent, and never exits with 2.
- Not included: Codex on the web and in the IDE, and tests that run the real Codex in CI (see the follow-up task on end-to-end tests).

## What Codex does

Recorded with Codex CLI 0.179.0 on Linux, with a scripted model, for current models (`gpt-6-sol`, which calls tools from JavaScript) and older ones (`gpt-5.5`, `gpt-5.4`):

| Topic | Observed |
| --- | --- |
| Input | The fields of Claude Code: `hook_event_name`, `session_id`, `cwd`, `prompt`, `tool_name`, `tool_input`, `source` |
| Output | `hookSpecificOutput.additionalContext` reaches the model for prompts and tools. `systemMessage` appears on the interactive screen, but not with `codex exec` |
| Edits | `tool_name` is `apply_patch`, and `tool_input.command` is the patch, with one or more files. This is also so if the model runs `apply_patch` in the shell |
| Reads | There is no read tool. Files are read with shell commands: `tool_name` is `Bash`, `tool_input.command` the command. If the command runs in another folder, the hook isn't told |
| Compaction | `SessionStart` with `source: compact` |
| Subagents | Send the parent's `session_id` and their own `agent_id`, also for prompts and tools |
| Folder | Hooks run in the folder Codex was started in, not in the repo's root |
| Several repos | If the workspace folder isn't a repo itself, its hooks run when Codex is started there. They aren't loaded when it is started in one of the repos inside |
| Trust | The project has to be trusted, and new or changed hooks have to be approved once. The interactive screen asks for it. `codex exec` skips them silently |

## Approaches

- **Separate `hook codex` that shares the code of `hook claude-code` (chosen).** The formats are the same today, so there is little new code. If they drift apart, only the inside changes, not the users' setup.
- **Tell Codex users to run `hook claude-code`.** No new command, but confusing, and Codex's rules for shell commands would also apply to Claude Code.
- **Without shell commands.** Simpler, but files would only be found after an edit. In Codex that would be most of the value lost.

Which folder is the project's root folder:

- **The current folder, unless `--root` is given (chosen).** The rule all commands already have. Codex has to be started in the folder with `.codex/hooks.json`, as Claude Code has to be started in the workspace root.
- **The root of the git repo.** Also works from a subfolder, but wrong for a workspace with several repos, or if the knowledge has its own repo.
- **The nearest folder with an `.okf-recall.yaml`.** The config file is optional, so nothing may depend on it.

## The command

```
okf-recall hook codex [--docs DIR] [--root DIR] [--max N]
```

It follows the same rules as the other hooks, including the optional config file. Setup is `.codex/hooks.json`, here with a config file. Without one, add `--docs docs/okf` to each command:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      { "hooks": [{ "type": "command", "command": "okf-recall hook codex" }] }
    ],
    "PostToolUse": [
      { "matcher": "Bash|apply_patch", "hooks": [{ "type": "command", "command": "okf-recall hook codex" }] }
    ],
    "SessionStart": [
      { "matcher": "compact", "hooks": [{ "type": "command", "command": "okf-recall hook codex" }] }
    ]
  }
}
```

- **Patches:** all added, updated, deleted and moved files count, as for Copilot. That code is shared.
- **Shell commands:** every file named in the command counts, found in the same way as in prompts: words that end in a file extension. Whether the command reads the file doesn't matter. A wrong match costs one line, once per session.
- Relative paths start at `cwd`.
- **Root folder:** as in all commands, the current folder unless `--root` is given. No searching, and nothing depends on git or on the config file.
- **Warnings** are shown to the user through `systemMessage`, each once per session, also if the config file is broken.

## Documentation

- `docs/codex.md`: setup, tested version, and limitations:
  - The project has to be trusted and the hooks approved, again after each change to them.
  - For a new file, the list arrives after it was written.
  - A file isn't recognized in a shell command if it has no extension, such as `Makefile`, if the command changes the folder first, or if it only appears in the output of a search.
  - `codex exec` doesn't show warnings.
  - Start Codex in the folder that contains `.codex`. In a subfolder of the same repo, the hooks run but don't find the knowledge folder, and show a warning. In another repo inside the workspace, Codex doesn't load them.
  - Windows: not tried yet.
- README: a row in "Supported agents", and the new command. Only the CLI counts as supported.

## Testing

- Unit tests use the recorded events, with shortened paths.
- Before release, the finished hook runs in the real CLI against the scripted model: prompt, read, patch, subagent, compaction and a broken config, with a current and an older model. Also with and without a config file, in a workspace with several repos where the knowledge has its own, and started in a subfolder.

## Left to the builder

How the code is shared, the wording of messages, and the exact text of the documentation.
