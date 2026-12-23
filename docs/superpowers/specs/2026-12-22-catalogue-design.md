# Catalogue instead of tags: design

Date: 2026-12-22. Status: rejected on 2026-12-23, never built.

**Outcome:** the benchmark from [Afterwards](#afterwards) ran first, with a script. A single sentence in the agent's instructions led to the right file in 20 of 20 tasks, the same as the full catalogue, with about 41,000 tokens less at the start. okf-recall was deprecated instead. See [docs/deprecation.md](../../deprecation.md). The design below is unchanged.

## Why

okf-recall finds knowledge files for a prompt by comparing words with `tags`. This works badly:

- **Tags have another purpose.** OKF defines them as "cross-cutting categories". Real bundles use them that way, so okf-recall lists too much or nothing.
- **Better words don't help enough.** Authors describe the solution, users describe the symptom.

Agent skills solve this differently: the model sees the name and description of every skill, and decides by meaning. okf-recall should do the same with knowledge files.

### Test

20 tasks for the public repo `spencerbeggs/effected`, each with one known right file among 371, and 5 tasks where no file applies:

| Method | Right file found | Files listed per task |
| --- | --- | --- |
| `tags`, as today | 2 of 20 | 3.1 |
| Keywords written for this purpose | 10 of 20 | 2.4 |
| Text search (BM25) in titles and descriptions, first 5 | 11 of 20 | 5 |
| Model sees all titles | 19 of 20 | 3.5 |
| Model sees all titles and descriptions | 20 of 20 | 2.9 |

The model was Sonnet 5.6. Both model methods ran twice, with the same score. On the 5 other tasks, only the text search listed anything.

This is a best case. The model was told to choose files, the tasks were written by someone who had seen the files' headers, and it is one repo. Whether agents use the catalogue without being told is still open, see [Afterwards](#afterwards).

## Goals and limits

- At the start of a session, the agent learns which knowledge files exist and what they are about.
- When it opens a code file, it is reminded of the files that apply to it.
- Works with any OKF bundle as it is. The only extra field is optional.
- Still offline, without a server or an AI model of its own. Never inserts file contents, never blocks.
- Not included: keywords, text search, matching commands or tool output, using OKF's `resource` field as a path, and writing the header fields for the user.

## Approaches

How the agent gets to know the files:

- **Catalogue at the start of the session (chosen).** Best result in the test, and nothing to maintain. Costs context in every session.
- **Keywords in their own field.** Costs almost no context, but found half as much, and someone has to write them for every file.
- **A small model picks files for each prompt.** Saves context in the main session, but needs network access and an account, and delays every prompt.

How a large catalogue gets into Claude Code, which accepts at most 10,000 characters from a hook:

- **Several hook entries, each printing one part (chosen).** Automatic and never outdated. The setup gets longer for large bundles.
- **A generated file, imported in `CLAUDE.md`.** No such limit, but it has to be generated again after every change, and causes merge conflicts.
- **Only an overview, and the agent asks for more.** Short, but it depends on the agent asking, which is the problem okf-recall is meant to solve. Used only if nothing else fits.

## The catalogue

One line for each stable file, sorted by path:

```
This project has 371 knowledge files. Before starting a task, open those that apply to it. Most tasks need none or a few.

- docs/okf/backend/order-states.md: Order states. What each order state means. Read when changing order handling.
```

It contains as much as fits, the same for all files:

1. path, title and description
2. path and title. The first line says that descriptions were left out
3. one line per folder with its number of files, and the command to see them: `okf-recall list docs/okf/backend`

If even the folders don't fit, the last line says how many are missing. A file without a title is shown with its description at level 2, and with its path only if it has neither.

### Size

One part has at most 10,000 characters, about 4,000 tokens in the test. In six real bundles, that is enough for 17 to 58 files with descriptions, or 75 to 131 with titles only.

For more, repeat the hook entry with `--part`:

```
okf-recall hook claude-code --part 1/4
okf-recall hook claude-code --part 2/4
...
```

- The second number sets the total size, and so what fits. The titles of `effected` (371 files) just fit into four parts, about 16,000 tokens.
- Every part starts with a line that says which part it is, because they can arrive in any order.
- A line is never split between parts. Descriptions are cut after 1,000 characters.
- Parts that aren't needed print nothing.
- The default is `--part 1/1`. More context is the user's decision.
- `--part` only affects the catalogue. Reminders come from their own hook entries.

Verified with Claude Code 2.1.355: four hooks with 10,000 characters each all reach the model, also when they run in parallel. With 10,001 characters, the model only sees a short preview. Characters are counted as UTF-16 units to be on the safe side, because Claude Code runs on JavaScript.

## The reminder

As today, a file is listed when the agent opens a code file that matches its path patterns, or when the prompt names such a file. Three things change:

- The field is called `x-paths` instead of `x-okf-recall-applies-to`. OKF recommends `x-<producer>-<name>`, but doesn't require it. The short name is easier to write and for other tools to adopt.
- The title is shown as well as the description.
- The prompt is only searched for paths, no longer for tags.

The catalogue doesn't count as listed: a file in it can still appear once as a reminder. `--max` and `max` only apply to reminders.

## Claude Code

| Event | What happens |
| --- | --- |
| `SessionStart`: `startup`, `clear` | Prints the catalogue |
| `SessionStart`: `compact` | Prints the catalogue, and reminders can appear again |
| `SessionStart`: `resume`, `fork` | Nothing. The conversation still contains the catalogue (verified for `resume`) |
| `UserPromptSubmit`, `PostToolUse` | Reminders |

The matcher of the `SessionStart` entry becomes `startup|clear|compact`. Existing setups have only `compact`, so they need this change to get a catalogue at the start.

With several parts, only the first resets the reminders and reports warnings.

**Subagents** get reminders, as today, but no catalogue, because it would cost the same context again for each of them. Claude Code has a `SubagentStart` event for this, which can be added later.

## Copilot

Copilot gets the catalogue with the first prompt of a session, and with the first prompt after compaction. Output for this event is known to reach the model, so no new hook is needed. The session memory records that the catalogue was given.

Limitation: if Copilot compacts in the middle of a task, the catalogue is missing until the next prompt.

To record before building this part, in the same way as for the existing hook: whether Copilot limits the length of `additionalContext`. If it does, `--part` works here too, with that limit.

## Commands

```
okf-recall list [FOLDER] [--part N/M] [--docs DIR] [--root DIR]
okf-recall match --file PATH [--docs DIR] [--root DIR] [--max N] [--session ID]
okf-recall hook claude-code [--part N/M] [--docs DIR] [--root DIR] [--max N]
okf-recall hook copilot [--part N/M] [--docs DIR] [--root DIR] [--max N]
```

- **`list`** is new. It prints the catalogue with descriptions and without a size limit, for all files or one folder below `--root`. With `--part`, it prints exactly what the hook would, so that users can see what fits. A folder without knowledge files is an error.
- **`match`** loses `--prompt`, because only tags needed it. Agents without hooks should run `okf-recall list` before a task instead.

## `check`

| Problem | Before | Now |
| --- | --- | --- |
| Neither tags nor paths are set | Error | No problem: the file is in the catalogue |
| `x-okf-recall-applies-to` is used | – | Error: renamed to `x-paths` |
| There is no title | Only reported if there is no description either | Warning |
| A tag contains a comma | Warning | Not checked, okf-recall ignores tags |

Everything else stays.

## Compatibility

This breaks existing setups: tags no longer do anything, `x-okf-recall-applies-to` and `match --prompt` are gone. Only pre-releases (0.1.0-rc.1 and rc.2) exist, so there is no transition period. `check` finds the old field name. The release notes list what to change.

## Documentation

- README: the new introduction, how to write a good title and description, the fields, `list`, and what the catalogue costs. Update the comparison with claude-mega-brain, which also loads an index at the start. The differences are the size limit and the reminders.
- `docs/claude-code.md` and `docs/copilot.md`: the new setup, how many parts to use, and the subagent limitation.

## Testing

- Unit tests: the three levels, exact limits including non-ASCII text, parts that together contain every file once, `list` for a folder, and all events in the tables above.
- In the real Claude Code: catalogue in one and in four parts, after `/clear`, after compaction, and on `resume` and `fork`.
- In the real Copilot CLI: first prompt, second prompt, after compaction.

## Afterwards

A small agent benchmark on `effected`, designed separately. It should show whether agents open the right files without being told to choose, whether their work gets better, and whether the catalogue beats a single line in `CLAUDE.md` that points to the bundle. If it doesn't, okf-recall may only be worth it for its reminders.

This can also run first, with a script in place of the finished feature.

## Left to the builder

How the code is split, and the exact wording of messages.
