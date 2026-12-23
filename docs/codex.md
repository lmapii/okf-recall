# okf-recall in Codex

First [install okf-recall](../README.md#install) where Codex runs. A [config file](../README.md#config-file) is optional, but keeps the setup shorter.

Codex can run a program on certain events, called [hooks](https://learn.chatgpt.com/docs/hooks). Save this as `.codex/hooks.json`:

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

Without a config file, use `okf-recall hook codex --docs docs/okf` in all three places.

The first two find matching files for prompts and for opened files. The third lets files be listed again after the conversation was compacted, because the agent may have lost the earlier list.

**Trust the project and approve the hooks** when Codex asks. It asks again when a hook changes. `codex exec` doesn't ask, it skips hooks that weren't approved.

**Start Codex in the folder that contains `.codex`.** This can also be a workspace folder with several repos, and the knowledge can have its own repo. In a subfolder, the hooks run but don't find the knowledge folder, and show a warning. In one of the repos inside the workspace, Codex doesn't load the workspace's hooks.

Observed with Codex CLI 0.179.0 on Linux:

- Codex reads files with shell commands. Files named in a command count as opened. Not recognized are files without an extension, such as `Makefile`, paths with spaces, shorthand such as `{a,b}.ts`, and files that only appear in the output, for example of a search. A path is also missed if the command runs in another folder or changes to one first.
- The list arrives after a file was edited, not before. Agents usually read a file first, so it normally comes in time. For a new file, it comes after the file was written.
- Each subagent gets its own list.
- Warnings, such as a mistake in the config file, appear on the interactive screen, but not with `codex exec`.

Not tried yet: Windows, macOS, and Codex in the IDE and on the web.
