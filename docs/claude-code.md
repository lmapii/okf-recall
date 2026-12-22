# okf-recall in Claude Code

First [install okf-recall](../README.md#install) where Claude Code runs.

Claude Code can run a program on certain events, called [hooks](https://code.claude.com/docs/en/hooks). Create the [config file](../README.md#config-file), then add these to the project's `.claude/settings.json`:

```json
{
  "hooks": {
    "UserPromptSubmit": [
      { "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}"] }] }
    ],
    "PostToolUse": [
      { "matcher": "Read|Edit|Write", "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}"] }] }
    ],
    "SessionStart": [
      { "matcher": "compact", "hooks": [{ "type": "command", "command": "okf-recall",
        "args": ["hook", "claude-code", "--root", "${CLAUDE_PROJECT_DIR}"] }] }
    ]
  }
}
```

Without a config file, add `"--docs", "docs/okf"` to the `args` of each hook instead.

The first two find matching files for prompts and for opened files. The third lets files be listed again after the conversation was compacted, because the agent may have lost the earlier list.

Observed with Claude Code 2.1.355 on Linux:

- Start Claude Code in the workspace root. In a subfolder it doesn't load these hooks.
- If okf-recall isn't installed, each hook reports a non-blocking error and work continues.
- The list arrives after a file was edited, not before. Agents usually read a file first, so it normally comes in time.
- Files the agent only sees in search results or through shell commands don't trigger a list.
