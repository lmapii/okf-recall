# okf-recall

okf-recall tells a coding agent which of your project's knowledge files matter for the task at hand, at the moment they matter.

Agents are good at finding code, because names, imports and errors lead from one file to the next. Usually nothing in the code leads to written knowledge, such as a decision, a convention or the meaning of an order state. The agent doesn't know the file exists, so it never looks for it. Listing every file in the agent's instructions works for ten files, but not for three hundred.

okf-recall closes that gap. When you send a prompt, or the agent opens a code file, it compares the prompt or path with the headers of your knowledge files. If any match, the agent gets one short list:

```
Relevant knowledge. Open what applies to your task before continuing.

- docs/okf/backend/order-states.md [Reference]: What each order state means. Read when changing order handling.
```

The agent decides what to open. okf-recall never inserts file contents, never blocks anything, and adds nothing if nothing matches. It is one small program that works offline, without a server, an index or an AI model of its own.

It works automatically in [Claude Code](#claude-code). [Other agents](#other-agents) can call it as a command.

## What is OKF?

The [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF) is an open, vendor-neutral format for knowledge that both people and agents read: a folder of Markdown files, one topic per file, each with a short YAML header. The files live in your repo, are reviewed like code and need no special tools.

OKF defines how knowledge is written down, not how an agent finds it. okf-recall does the finding. It uses a few of the header fields from the [OKF specification](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md) (v0.3) and adds one of its own, `x-okf-recall-applies-to`. Your files remain ordinary OKF files and stay useful without okf-recall.

## What it is not

- **Not a search engine or a memory.** It compares words and paths, not meaning, and never writes knowledge files. A file with poor tags and paths isn't found.
- **Not an authoring tool or an OKF validator.** [`okf-recall check`](#checking-your-files) only covers what okf-recall itself uses, not the whole OKF specification.
- **Not a judge of quality.** It skips drafts and deprecated files, but ignores OKF's fields for sources, verification and expiry (`stale_after`).
- **Not a way to enforce rules.** The agent can ignore the list. If some files are binding, such as decisions, say so in the agent's instructions.

See [What else you need](#what-else-you-need) for tools that cover some of this.

## Quick start

1. [Install](#install) okf-recall.

2. In your project, save this as `docs/okf/backend/order-states.md`:

   ```markdown
   ---
   type: Reference
   title: Order states
   description: What each order state means. Read when changing order handling.
   tags: [order state, order status]
   x-okf-recall-applies-to: ["backend/**/orders*"]
   ---

   An order is `open` until it is paid, then `paid`, then `shipped`.
   ```

3. Try it from the project's root folder. The first command matches a tag, the second a path; the code file doesn't have to exist:

   ```
   okf-recall match --docs docs/okf --prompt "Add a new order state"
   okf-recall match --docs docs/okf --file backend/api/orders.ts
   ```

   Both print the list shown above.

4. Add the [Claude Code hooks](#claude-code), so that this happens by itself.

## Install

Download the archive for your system from the [releases page](https://github.com/lmapii/okf-recall/releases), unpack it and put `okf-recall` in a folder on your `PATH`. The programs aren't signed, so Windows and macOS may warn about the first start or block it.

Or, with Go installed:

```
go install github.com/lmapii/okf-recall@latest
```

### In a container

The hooks run where Claude Code runs. If that is a container, install okf-recall in the container, not on your computer.

For a dev container, add this to `.devcontainer/devcontainer.json` and rebuild the container:

```json
"features": {
  "ghcr.io/lmapii/okf-recall/okf-recall:0": { "version": "0.1.0-rc.1" }
}
```

In your own Dockerfile, run the same install script as root:

```dockerfile
ADD https://raw.githubusercontent.com/lmapii/okf-recall/main/features/src/okf-recall/install.sh /tmp/install-okf-recall.sh
RUN VERSION=0.1.0-rc.1 sh /tmp/install-okf-recall.sh
```

Without a version, both install the latest full release; pre-releases need their version. Debian, Ubuntu and Alpine images work as they are, others need `curl`.

To check the installation, run `okf-recall --version` in the container. Then add the hooks as described under [Claude Code](#claude-code).

## Writing knowledge files

Put the files anywhere below one knowledge folder. The examples use `docs/okf`, but any folder works. These header fields matter to okf-recall:

| Field | Meaning | Used for |
| --- | --- | --- |
| `type` | What kind of file it is, such as `Reference` or `Decision`. Free text, and the only required field. | Shown in the list |
| `title` | Name of the topic | Shown if there is no `description` |
| `description` | What the file covers and when to read it | Shown in the list |
| `tags` | Words that should bring the file up | Matched against the prompt |
| `status` | `draft`, `stable` (default) or `deprecated` | Only `stable` files are listed |
| `x-okf-recall-applies-to` | The code the file applies to, as path patterns | Matched against code files |

You can use all other OKF fields too; okf-recall ignores them. It also ignores `index.md`, `log.md` and files without a header. If a header can't be used, you get a warning.

For good matches:

- **Say when to read it** in the `description`. The agent decides from that line whether to open the file.
- **Use the words people type** as `tags`, including synonyms. Avoid words that occur in every other prompt.
- **Set at least one** of `tags` and `x-okf-recall-applies-to`. Without either, the file is never listed. [`okf-recall check`](#checking-your-files) finds such files.

## When a file is listed

| What happens | The file is listed if |
| --- | --- |
| You send a prompt | one of its tags occurs in the prompt |
| Your prompt names a code file, for example with `@path` | the path matches `x-okf-recall-applies-to` |
| The agent reads, edits or writes a file | the path matches `x-okf-recall-applies-to` |

- Tags match whole words, ignoring case, with an optional plural "s".
- Path patterns start at the project's root folder and use forward slashes. `*` stays within one folder level, `**` covers any depth.
- Each file is listed once per session, separately for each subagent. After Claude Code compacts the conversation, files can be listed again.
- At most 5 files are listed with their description, the rest by path only. `--max`, or `max` in the [config file](#config-file), changes that.

## Config file

To avoid repeating the same options, put them in a file called `.okf-recall.yaml` in the project's root folder:

```yaml
docs: docs/okf
max: 5              # optional
ignore:             # optional, only used by check
  - "dist/**"
  - "**/generated/**"
```

Then `--docs` is no longer needed:

```
okf-recall check
```

Use either the file or the options, they are never mixed:

- **Without `--docs`,** the settings come from the file. Adding `--max` or `--ignore` is an error.
- **With `--docs`,** the file is not used at all.

The other options work in both cases. [Commands](#commands) lists all of them.

Put patterns in quotes, because characters such as `*`, `{` and `#` have a special meaning in YAML. A mistake in the file, such as an unknown setting, is an error; the Claude Code hooks show it as a warning and work continues.

## Checking your files

A file with a mistake in its header is easily overlooked, because it just never gets listed. `okf-recall check` finds such files:

```
okf-recall check --docs docs/okf
```

It prints one line per problem, and nothing if all is well:

```
docs/okf/a.md: error: never listed: has neither tags nor x-okf-recall-applies-to
docs/okf/b.md: warning: "backend/**" matches no file
```

| Problem | Level |
| --- | --- |
| The knowledge folder doesn't exist | Error |
| The file can't be used: unreadable header, no `type`, unknown `status` or invalid path pattern | Error |
| The header doesn't start on the first line | Error |
| Neither `tags` nor `x-okf-recall-applies-to` is set | Error |
| A path pattern matches no file in the project | Warning |
| There is no `description` | Warning |
| A tag contains a comma, as in `tags: a, b`: without brackets, this is one tag | Warning |

Drafts and deprecated files are only checked for headers that can't be used.

The exit code is 1 if there are errors, otherwise 0. A pattern without matches is only a warning because the code may not exist yet. With `--strict`, warnings lead to exit code 1 too.

To see whether a pattern matches, `check` looks at all files below the project's root folder, except in `.git` and `node_modules`. Use `--ignore` to leave out more, such as build output. It takes the same kind of pattern as `x-okf-recall-applies-to` and can be repeated. Keep the quotes, otherwise the shell may replace the pattern:

```
okf-recall check --docs docs/okf --ignore "dist/**" --ignore "**/generated/**"
```

A longer list is easier to keep in the [config file](#config-file).

In GitHub Actions, the problems also appear on the pull request:

```yaml
- uses: actions/checkout@v7
- uses: actions/setup-go@v7
  with:
    go-version: stable
- run: |
    go install github.com/lmapii/okf-recall@latest
    okf-recall check --docs docs/okf
```

With a [config file](#config-file), leave out `--docs docs/okf`.

## Claude Code

Claude Code can run a program on certain events, called [hooks](https://code.claude.com/docs/en/hooks). Create the [config file](#config-file), then add these to the project's `.claude/settings.json`:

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

## Other agents

Only Claude Code is supported directly. For any other agent, `okf-recall match` prints the same list as plain text. Call it from a script, or tell the agent in its instructions (such as `AGENTS.md`) to run it before starting a task:

```
okf-recall match --docs docs/okf --prompt "<the task>" --file <code file>
```

That is less reliable, because the agent has to remember to do it.

## What else you need

okf-recall is only as useful as the files it points to. Two things are not included:

- **Help with writing and maintaining the files.** The OKF project has [agent skills](https://github.com/open-knowledge-format/open-knowledge-format/tree/main/skills) for this: `okf-generate` writes and updates files, `okf-consume` answers questions from them. They don't know what okf-recall needs, so ask for a `description` that says when to read the file, `tags` that people would type, and `x-okf-recall-applies-to`. A skill that covers this doesn't exist yet.
- **Validation against the OKF specification (optional).** [`okf-recall check`](#checking-your-files) covers what okf-recall uses, but not, for example, links to missing files. For that, add the GitHub Action of [okf-skills](https://github.com/ekar-is/okf-skills) to your workflow:

  ```yaml
  - uses: ekar-is/okf-skills@v1
    with:
      bundle: docs/okf
  ```

  The alternative is the script `validate.py` that comes with `okf-generate`. It needs Python with PyYAML, and has to be copied into your project.

## Related projects

Many tools work with OKF files. These are the closest, as described in their own documentation in December 2026:

| Project | What it does | How the agent gets to the knowledge |
| --- | --- | --- |
| **okf-recall** | Points to existing files | Gets a short list when a prompt or an opened code file matches |
| [claude-mega-brain](https://github.com/guhcostan/claude-mega-brain) | Claude Code plugin that loads an index of the knowledge | Gets the index when a session starts, and linked files when it reads one |
| [okf-agent-memory](https://github.com/okf-memory/okf-agent-memory) | Project memory that agents search and write to | Searches by itself, prompted by its instructions |
| [okf-skills](https://github.com/ekar-is/okf-skills) | Skills and scripts to write, maintain, validate and visualize files | Uses a skill or an MCP server |
| [okf](https://github.com/okfcli/okf) | Command line tool to create, validate and search files | Runs a search command |

In short: with few files, an index at the start of the session may be all you need. If agents should build up the knowledge themselves, use a memory. okf-recall is for a larger set of files that people maintain, where only a few matter at a time. As they all work with OKF files, you can combine them, for example okf-skills for writing and okf-recall for finding.

## Commands

```
okf-recall match [--docs DIR] [--prompt TEXT] [--file PATH] [--root DIR] [--max N] [--session ID]
okf-recall hook claude-code [--docs DIR] [--root DIR] [--max N]
okf-recall check [--docs DIR] [--root DIR] [--strict] [--ignore PATTERN]...
okf-recall --version
```

Without `--docs`, the settings `docs`, `max` and `ignore` come from [`.okf-recall.yaml`](#config-file) in `--root`.

| Option | Commands | In the config file | Meaning |
| --- | --- | --- | --- |
| `--docs DIR` | all | `docs` | Knowledge folder, relative to `--root`. Without it, the config file is used |
| `--max N` | `match`, `hook` | `max` | How many files are listed with a description (default 5); the rest by path only |
| `--ignore PATTERN` | `check` | `ignore` (a list) | Files to leave out when looking for patterns without matches; can be repeated |
| `--root DIR` | all | – | Project folder, also where the config file is (default: current folder) |
| `--strict` | `check` | – | Warnings also lead to exit code 1 |
| `--prompt TEXT`, `--file PATH` | `match` | – | What to find knowledge files for; at least one is needed |
| `--session ID` | `match` | – | List each file only once per ID |

What was already listed is remembered in `okf-recall` in the user's cache folder, for up to 30 days.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to build, test and release okf-recall.

## License

[MIT](LICENSE)
