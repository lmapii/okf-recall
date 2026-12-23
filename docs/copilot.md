# okf-recall in GitHub Copilot

First [install okf-recall](../README.md#install) where Copilot runs, and create the [config file](../README.md#config-file).

Copilot can run a program on certain events, called [hooks](https://docs.github.com/en/copilot/reference/hooks-reference). Save this as `.github/hooks/okf-recall.json`:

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

Without a config file, add `--docs docs/okf` to each command instead.

The first two find matching files for prompts and for opened files. The third lets files be listed again after the conversation was compacted, because the agent may have lost the earlier list.

**Trust the folder** when Copilot asks. Until then, it skips the project's hooks.

**Start Copilot in the folder that contains `.github`,** or in a subfolder of the same repo. It can also be a workspace folder with several repos, and the knowledge can have its own repo. In one of the repos inside the workspace, Copilot doesn't load the workspace's hooks.

Observed with Copilot CLI 1.0.129 on Linux:

- The list arrives after a file was edited, not before. Agents usually read a file first, so it normally comes in time. For a new file, it comes after the file was written.
- Files the agent only sees in search results or through shell commands don't trigger a list.
- Warnings, such as a mistake in the config file, go to the agent with the request to tell you. A hook has no known way to show them directly.
- If the project also has the [Claude Code hooks](claude-code.md), Copilot tries to run those too, but without their arguments. They fail, which only appears in Copilot's log. You still get one list.

GitHub's documentation says that Copilot ignores what a hook returns for a prompt. In the version above, it doesn't. If you only get lists for opened files, but never for the `tags` in a prompt, your version may behave as documented.

## Not tried yet

- **VS Code.** Choose **Copilot** as the session target. According to [its documentation](https://code.visualstudio.com/docs/copilot/customization/hooks), this uses the same hooks and the same file as the CLI. The older **Local** target works differently and isn't supported: you may get no lists there, and no warning either.
- **Subagents.** They should get their own list, as in Claude Code.

The Copilot cloud agent isn't supported.
