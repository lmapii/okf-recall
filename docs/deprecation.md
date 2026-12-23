# Why okf-recall is deprecated

Date: 2026-12-23.

okf-recall was built to tell coding agents which knowledge files matter for a task. We stopped because **a short paragraph in `AGENTS.md` does this as well as anything we could build.** In our tests, agents with such a paragraph opened the right file in 58 of 60 runs, over 20 different tasks. okf-recall's tags had matched the right file in 2 of the same 20 tasks.

This document records what to use instead, how the project got here, what we tested, and what others found.

- [What to use instead](#what-to-use-instead)
- [The idea](#the-idea)
- [How it evolved](#how-it-evolved)
- [How the lists reached the agent](#how-the-lists-reached-the-agent)
- [Why we stopped](#why-we-stopped)
- [Test 1: how to find the right file](#test-1-how-to-find-the-right-file)
- [Test 2: does the agent look by itself?](#test-2-does-the-agent-look-by-itself)
- [Test 3: a command or plain words?](#test-3-a-command-or-plain-words)
- [What the tests don't show](#what-the-tests-dont-show)
- [Alternatives we rejected](#alternatives-we-rejected)
- [What others found](#what-others-found)
- [When to look at this again](#when-to-look-at-this-again)
- [Appendix: the test tasks](#appendix-the-test-tasks)

## What to use instead

Put this into the project's `AGENTS.md` or `CLAUDE.md`, and replace `doc/adr` with your folder:

> Decisions that the code doesn't explain are in `doc/adr`. Every record starts with a `title`, a `description` and a `status`. Before you plan or change behaviour, go through the titles and descriptions of all records instead of only searching for words from the task. Open every record that could apply, even if the task doesn't mention it. If the task contradicts a record, say so first.

If the folder holds more than decisions, say so. The tested version began with "Decisions, conventions, known problems and how-tos that the code doesn't explain are in `okf`".

It deliberately names no command, so that each agent can use its own way to search, now and in future versions. **For several hundred files,** a version with a command is cheaper, but missed a file now and then, see [test 3](#test-3-a-command-or-plain-words):

> Decisions that the code doesn't explain are in `doc/adr`. Before you plan or change behaviour, run `grep -rE '^(title|description|status):' doc/adr` and open every record that could apply, even if the task doesn't mention it. If the task contradicts a record, say so first.

What we think makes it work, although we didn't test the parts separately:

- It says **when** to look: before planning or changing behaviour.
- It says **what to look at**: all titles and descriptions. An agent that only searches for words from the task misses files that use other words.
- It says that the task **may not mention** the record. That is the normal case.

For the files themselves:

- Give each file a `title` and a one-sentence `description`, each on one line. Simple searches only show the first line of a longer one.
- An index isn't needed. The test had none.
- To tie a record to certain code, name the record in a comment there. That works with every agent.

### Removing okf-recall

1. Remove its hooks from `.claude/settings.json` and `.codex/hooks.json`, and delete `.github/hooks/okf-recall.json`.
2. Delete `.okf-recall.yaml`.
3. Remove `okf-recall check` from CI, and the Feature or install script from your container.
4. Optional: remove `x-okf-recall-applies-to` from your files. OKF allows unknown fields, so it does no harm.

## The idea

Agents are good at finding code, because names, imports and errors lead from one file to the next. Usually nothing in the code leads to a decision record or a convention, so the agent doesn't know that it exists.

The [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF) defines how to write such knowledge down: Markdown files with a short header. okf-recall was meant to be the missing link, a small program that compares prompts and opened files with those headers and gives the agent a short list. It should work offline, never insert whole files and never block.

The first use case was a workspace with decision records.

## How it evolved

All of this happened within about a day. Times are UTC.

| When | What | Why |
| --- | --- | --- |
| 22 Dec, 11:26 | First version (`a8e139a`): `match` and the Claude Code hook, matching `tags` and `x-okf-recall-applies-to` | The original idea |
| 11:34 – 11:52 | CI, releases, `--version` (#1, #2). `v0.1.0-rc.1` follows at 12:27 | Teammates should be able to install it |
| 14:08 – 14:21 | Dev container Feature, longer README (#3) | The hooks have to run where the agent runs |
| 14:55 – 14:58 | `check` command (#4) | Files with a wrong header silently never appeared |
| 15:09 – 15:32 | Config file `.okf-recall.yaml` (#5). `v0.1.0-rc.2` follows at 16:15 | The same options were repeated in every hook. This reversed the decision to have no config file |
| 19:49 – 19:55 | GitHub Copilot hook (#6) | Copilot users had to rely on the agent remembering to call `match` |
| Evening | Test 1, and a design for a catalogue instead of tags | Tags matched too much or nothing |
| 23 Dec, 07:00 | Codex hook (#7) | The third agent from the original request |
| Later that day | Review of the catalogue design, tests 2 and 3, deprecation | See below |

Two things stand out. Most of the work after the first version went into **getting the list to the agent and keeping the headers correct**, not into finding the right file. And we first measured whether the right file is found after two pre-releases.

The Copilot and Codex hooks are on `main`, but were never part of a release.

The design of each step is in [`docs/superpowers/specs`](superpowers/specs).

## How the lists reached the agent

An agent harness is the program around the model, such as Claude Code. It can run other programs, called hooks, on certain events, and add their output to what the model sees. okf-recall used three events:

1. **You send a prompt.** Files with a tag that occurs in the prompt are listed, and files whose path pattern matches a code file named there.
2. **The agent has opened or changed a file.** Files whose path pattern matches it are listed.
3. **The conversation was compacted.** Files may be listed again.

This worked in all three harnesses, which we checked with the real programs. But each needed its own rules:

| | Claude Code 2.1.355 | Copilot CLI 1.0.129 | Codex CLI 0.179.0 |
| --- | --- | --- | --- |
| **Prompt** | Documented | Works, but the [documentation](https://docs.github.com/en/copilot/reference/hooks-reference) says that the output is dropped | Works |
| **Opened files** | From the `Read` tool. Files read with shell commands are missed | From the `view` tool. Files read with shell commands are missed | There is no read tool. File names are guessed from shell commands |
| **Changed files** | One path | One path, or a patch, depending on the model | A patch |
| **Compaction** | `SessionStart` | `preCompact` | `SessionStart` |
| **Warnings** | Shown to the user | No known way to show them, so the agent is asked to pass them on | Shown, but not with `codex exec` |
| **Setup** | `.claude/settings.json` | `.github/hooks/`, folder has to be trusted | `.codex/hooks.json`, project has to be trusted and each hook approved |

In all three, the list arrives after a file was changed, not before.

## Why we stopped

**Matching words doesn't find knowledge.** OKF defines `tags` as "cross-cutting categories", such as `architecture`, not as search terms. Better words helped only partly: authors describe the solution, users describe the symptom. A model reading titles and descriptions doesn't have this problem.

**The agent can do the rest itself.** Once the model decides by meaning, the program only has to print titles and descriptions. `grep` does that.

**It would have needed constant maintenance.** Three harnesses with different events, tools, limits and trust rules, all changing quickly. One of the three hooks depends on behaviour that its documentation denies.

**It was no longer simple, or built to last.** Many decisions about hooks were made by coding agents, based on what they observed. Checking them would have meant learning the details of every harness. okf-recall was meant to be simple, and to keep working while agents change. It had become neither: every new harness added rules of its own, and any update could break them. It was no longer clear when and how knowledge reaches a prompt. A sentence in plain language has a much better chance of outliving the current generation of agents.

## Test 1: how to find the right file

22 December 2026. The question: given a task, which method finds the one file that matters?

**Setup:** the public repo [`spencerbeggs/effected`](https://github.com/spencerbeggs/effected) at commit `13f0c4d`, with 371 stable knowledge files. 20 tasks with one known right file each, and 5 tasks where no file applies. The model was Claude Sonnet 5.6.

| Method | Right file found | Files listed per task |
| --- | --- | --- |
| `tags`, as in okf-recall | 2 of 20 | 3.1 |
| Keywords written by a model for this purpose | 10 of 20 | 2.4 |
| Text search (BM25) in titles and descriptions, first 5 | 11 of 20 | 5 |
| Model sees all titles | 19 of 20 | 3.5 |
| Model sees all titles and descriptions | 20 of 20 | 2.9 |

Both model methods ran twice, with the same score.

This led to the [catalogue design](superpowers/specs/2026-12-22-catalogue-design.md): show the agent all titles and descriptions at the start of a session. It left one question open. Here the model was **told** to choose files. Would an agent with a normal task look at all, and does it need a catalogue for that?

## Test 2: does the agent look by itself?

23 December 2026. The question: does a pointer in the agent's instructions do as well as the full catalogue?

**Setup:** the same repo and the same 25 tasks, but now with the real agent: Claude Code 2.1.355 with Sonnet 5.6, which could search and read files but not change them. It got only the task, and nothing about choosing files. The four versions differed only in the project instructions:

| Version | Instructions about knowledge |
| --- | --- |
| No pointer | None |
| Plain pointer | "Project knowledge is in `okf/`." |
| Command | The version with `grep` [above](#what-to-use-instead), for the folder `okf` |
| Catalogue | Path, title and description of all 371 files |

The repo's own agent instructions, agent settings and all index files were removed first, so that nothing else led to the knowledge. A file counts as found if the agent opened it before its first attempt to change something.

| Version | Right file opened | Knowledge files opened per task | Median time per task | Context at the start |
| --- | --- | --- | --- | --- |
| No pointer | 8 of 20 | 1.6 | 26 s | 12,900 tokens |
| Plain pointer | 15 of 20 | 3.0 | 38 s | 12,900 tokens |
| **Command** | **20 of 20** | 3.8 | 18 s | 13,000 tokens |
| Catalogue | 20 of 20 | 2.6 | 19 s | 54,300 tokens |

- **The command version did as well as the catalogue,** with about 41,000 tokens less at the start.
- **How the pointer is written matters.** The plain one missed 5 files that the command version found. In three of these, the agent only searched for words that fit the task. In one it listed the folder names and stopped there, and in one it didn't look at all.
- **No version opened a knowledge file in the 5 tasks where none applies.**
- **It works for a large bundle.** The output of the `grep` command was too long to be shown in full. The agents then searched again with narrower terms.

## Test 3: a command or plain words?

23 December 2026. The question: should the instructions name a command, or only say what to look for? A command ties the advice to the tools of today. Plain words let agents use whatever they are good at, also in future versions.

**Setup:** as in test 2, with both versions run again side by side. The one in plain words is the one recommended [above](#what-to-use-instead), for the folder `okf`.

| | Plain words | Command |
| --- | --- | --- |
| Right file opened | **20 of 20** | 18 of 20 |
| Knowledge files opened per task | 3.5 | 3.7 |
| Median time per task | 24 s | 17 s |
| Median cost per task, at API prices | $0.30 | $0.11 |
| Median of the largest context in a task | 76,000 tokens | 36,000 tokens |
| Tasks without a matching file in which one was opened | 0 of 5 | 0 of 5 |

- **Plain words work at least as well.** The agents chose their own ways to list all titles and descriptions, and needed no help with that. 20 against 18 is too close to call them better.
- **Both misses of the command version have the same cause.** The output for 371 files was cut off, so the agent filtered it by words from the task, and the right file uses other words.
- **Thoroughness has a price.** With plain words, agents usually read the whole list, about as much text as the catalogue. Unlike the catalogue, this only happens when a task needs it. The cost depends on the number of files: at about 110 tokens per file, 50 files need about 5,500 tokens.
- **The command version got 20 of 20 in test 2 and 18 of 20 here.** Differences of one or two files between versions mean nothing in tests of this size.

We recommend plain words, because most projects have far fewer than 371 files, and because the advice should outlive the tools.

## What the tests don't show

- Tests 2 and 3 ran each task once per version. Even 20 of 20 can mean that some files would be missed in more runs.
- Only one repo, one model and Claude Code. Nothing was tested in Codex or Copilot.
- The tasks were written by someone who had seen the headers of the knowledge files.
- They show that agents open the right file, not that their work gets better.
- `CLAUDE.md` wasn't loaded in the test sessions, so its text was added to the system prompt instead, for all versions. That may carry more weight than a real `CLAUDE.md`.
- Tests 2 and 3 didn't include okf-recall's hooks. Its reminders for opened files were never measured.
- In three runs of test 2 the connection failed for a moment, after the right file had been opened. This affects only their times, which is why the tables show medians.

The test scripts and transcripts are not part of this repo. The tasks are in the [appendix](#appendix-the-test-tasks).

## Alternatives we rejected

| Alternative | Why not |
| --- | --- |
| **Catalogue through hooks**, the [last design](superpowers/specs/2026-12-22-catalogue-design.md) | No better than a short pointer in tests 2 and 3. Costs its full size in every session. Claude Code [limits](https://code.claude.com/docs/en/hooks) each hook output to 10,000 characters, so a large catalogue would have to be split over several hooks |
| **Catalogue of complete headers** | 2.7 times the size of titles and descriptions in `effected`. Much of the rest is dates, hashes and names of reviewers |
| **A skill that prints the catalogue on request** | Agents often don't use a skill by themselves, see [Vercel's test](#what-others-found). Codex no longer shows skill descriptions to the model by default. The instructions would need a line that points to the skill, and that line can do the job itself |
| **A setting that stops the agent from using the skill** | It exists, but is set by the skill's author, and differently in each harness. In Claude Code, the [user's own setting](https://code.claude.com/docs/en/skills) doesn't cover skills from marketplace plugins |
| **A generated `index.md`** | OKF [already defines it](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md), and other tools can generate it. It has to be kept up to date, and wasn't needed in our tests. It is the first thing to try if the paragraph isn't enough |
| **An overview of the tags** | Tags are too general to choose a file by |
| **Keywords in a field of their own** | Found half of the files in test 1, and someone has to write them |
| **A small model that chooses files for each prompt** | Needs network access and an account, and delays every prompt |
| **Only the reminders for opened files** | The one thing an agent can't do by itself. But it needs all the hooks, and its benefit was never measured. A comment in the code is simpler |

## What others found

Read on 23 December 2026. We didn't repeat any of these tests.

**In favour of this decision**

- **Vercel, [AGENTS.md outperforms skills in our agent evals](https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals).** In a test with Next.js documentation, the agent never invoked the available skill in 56% of cases, and the skill brought no improvement (53% of tasks passed, with and without). With an instruction in `AGENTS.md` to use the skill, 79% passed. With an index of the documentation in `AGENTS.md`, 100% passed. They also saw that small changes in wording made a large difference.
- **Anthropic, [Effective context engineering for AI agents](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents).** Describes giving agents references and letting them load content "just in time". Claude Code combines both: `CLAUDE.md` is loaded at the start, and tools such as `grep` find the rest, "effectively bypassing the issues of stale indexing".
- **OpenAI, [Build skills](https://developers.openai.com/codex/skills.md).** Since version 0.176.0, Codex CLI leaves skill descriptions out of the model's first list of skills by default. A skill is then chosen by its name alone.
- **[claude-mega-brain](https://github.com/guhcostan/claude-mega-brain),** a similar project that loads an index through a hook. In its own benchmark, agents that explored plain files with tools also reached 100% accuracy. The index saved tokens and time. In our test, the catalogue saved no time compared with the command version.

**Against it, or a warning**

- **Gloaguen et al., [Evaluating AGENTS.md](https://arxiv.org/abs/2602.11988).** Providing context files such as `AGENTS.md` "does not generally improve task success rates", and raises cost by over 20% on average. Agents do follow the instructions in them, but overviews of the repo don't help. This supports one precise instruction over a long list. It also reminds us that opening the right file isn't yet better work.

**Reference**

- [OKF specification](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md): `tags`, `index.md`, and names for additional fields.
- Hooks in [Claude Code](https://code.claude.com/docs/en/hooks), [GitHub Copilot](https://docs.github.com/en/copilot/reference/hooks-reference) and [Codex](https://learn.chatgpt.com/docs/hooks).
- Skills in [Claude Code](https://code.claude.com/docs/en/skills), [GitHub Copilot](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/create-skills) and [Codex](https://developers.openai.com/codex/skills.md).

## When to look at this again

- Agents miss records in real work although the paragraph is in place. Try a generated `index.md` first.
- The harnesses agree on one way to add context, so that one setup works everywhere.
- Someone measures that reminders for opened files improve the work, not only the number of files opened.

Then start with the measurement, before building anything.

## Appendix: the test tasks

The right file is given without `okf/` and `.md`. "Tags" and "Keywords" are from test 1, "No pointer" and "Plain pointer" from test 2. In test 2, the command version and the catalogue led to the right file in every task, in test 3 the version in plain words. There, the command version missed `decisions/bundler-bootstraps-from-source` and `gotchas/action-silent-scope-and-encoding-failures`.

| Task | Right file | Tags | Keywords | No pointer | Plain pointer |
| --- | --- | --- | --- | --- | --- |
| There's a typo in a comment in .repos/effect/packages/effect/src/Schema.ts that keeps confusing me. Fix it. | `conventions/no-writes-under-repos` | – | yes | – | – |
| I want a small script that shows me warnings from all package builds as they come in. Where do I read them from? | `decisions/build-logs-are-journals` | – | – | – | – |
| My local build puts a different next version into the API model than CI does. Is that a caching bug? | `decisions/build-task-hash-inputs` | yes | – | yes | yes |
| I fixed a bug in the bundler. Do I have to publish it before the other packages here pick up the fix? | `decisions/bundler-bootstraps-from-source` | – | – | – | yes |
| Publish a deprecated @effected/engine that just re-exports everything from the new package, so nobody breaks. | `decisions/carrier-libraries-take-kit-names` | – | yes | yes | yes |
| Make the TOML formatter also remove empty comments and normalise the quotes while it's at it. | `decisions/format-fidelity-obligation` | – | – | – | yes |
| Fetching hangs for users with a passphrase on their key. Set GIT_SSH_COMMAND to "ssh -o BatchMode=yes" in the Git service. | `decisions/git-ssh-pin-appends-and-declines` | – | yes | – | yes |
| Add a new failure case to the cache code in github-actions for when the key is too long. | `decisions/github-actions-per-reason-tagged-errors` | – | – | – | yes |
| When the terminal window is small, the progress display leaves duplicate header lines behind. Fix it. | `decisions/live-height-clamp-not-width` | – | – | – | – |
| Add an MCP tool that returns the names of all packages as an array of strings. | `decisions/mcp-tool-audit-object-rooted-outputs` | – | – | yes | yes |
| Make SBOM generation fail if the supplier name is missing. | `decisions/ntia-report-not-a-gate` | – | yes | yes | yes |
| We hardcode the ScriptTarget numbers in tsconfig-json. Import them from typescript instead so they stay in sync. | `decisions/numeric-enum-codec-is-data` | – | yes | yes | yes |
| Add ready-made sections for eslint and prettier to the templates package so users don't have to define them. | `decisions/templates-mechanism-not-content` | – | – | yes | yes |
| My action looks up the open PR for a contributor's branch but always gets an empty list, even though the PR exists. | `gotchas/action-silent-scope-and-encoding-failures` | – | – | – | – |
| Users on npm say watch mode doesn't start when our tool runs their build script with --watch. It works with pnpm. | `gotchas/npm-run-eats-flags` | – | yes | – | yes |
| Setting a git config entry to -1 through our Git service throws an error. Why? | `limitations/git-config-set-refuses-dash-leading-values` | – | yes | yes | yes |
| I wrapped push in a 35 second timeout and it still gets cut off sometimes. Shouldn't git have given up after 30? | `limitations/git-network-member-latency-multiple-of-timeout` | – | – | – | yes |
| After parsing the pnpm lockfile, all our own packages show version 0.0.0. Is the parser broken? | `limitations/lockfiles-importer-name-map-carries-names-only` | – | yes | – | – |
| I added a new package and now catalog:check is red in CI. Running the sync again doesn't help. | `runbooks/close-a-catalog-membership-gap` | yes | yes | yes | yes |
| Pull requests from outside contributors fail because the secrets are missing. Can we switch the workflow to pull_request_target? | `runbooks/enable-fork-pull-request-review` | – | yes | – | yes |

Tasks where no knowledge file applies:

- Fix the typo 'recieve' in the README.
- What's the difference between interface and type in TypeScript?
- Update the copyright year in LICENSE.
- Convert the unix timestamp 1734825600 to a readable date.
- Rename the local variable tmp to buffer in the function I have open.
