# Config file: design

Date: 2026-12-22. Status: approved.

## Why

Projects with many `--ignore` patterns get long commands, and `--docs` is repeated in every hook, in CI and in manual calls. A project should be able to write these settings down once.

This reverses the original decision that there is no config file.

## Goals and limits

- Either the file or the options, never a mix. There are no rules about which value wins.
- All commands follow the same rule.
- Calls with `--docs` behave as before.
- A mistake in the file is always reported, but never blocks the agent.

## The file

`.okf-recall.yaml` in `--root`. Other folders and other names are not searched.

```yaml
docs: docs/okf
max: 5              # optional
ignore:             # optional, only used by check
  - "dist/**"
  - "**/generated/**"
```

The keys mean the same as the options of the same name, with the same default for `max` and the same rules for patterns. `docs` is required.

## Which one is used

`--docs` decides:

| Call | Result |
| --- | --- |
| With `--docs` | Options only. The file is not read, even if it is broken |
| Without `--docs` | `docs`, `max` and `ignore` come from the file |
| Without `--docs`, but with `--max` or `--ignore` | Error |
| Without `--docs`, and there is no file | Error that names both ways |
| `--docs ""`, for example from an unset variable in CI | Error. The file is not used |

`--root`, `--prompt`, `--file`, `--session` and `--strict` are always options and work with the file. `--strict` is one of them because CI and local runs may differ.

## Mistakes in the file

Errors are: unreadable file, invalid YAML, unknown or duplicate key, wrong type, missing `docs`, invalid pattern. Every command checks the whole file, including keys it doesn't use.

`match` and `check` print the error and exit with 1. The hook shows it as a warning and exits with 0.

## Approaches

- **Fixed file, used if `--docs` is missing (chosen).** No new option, and existing setups don't change.
- **`--config FILE`.** More explicit, but every call repeats it, and it needs its own conflict rules with `--docs`.
- **File with options that override it.** More flexible, but mixes both, and raises questions such as whether `--ignore` adds to the list or replaces it.

YAML rather than JSON: it allows comments on why something is ignored, the library is already included, and the knowledge files use it too. Patterns that start with `*` need quotes, as in their headers.

## README

Describe the file, use it in the hook setup, and mention it for `--ignore`, CI and "Commands".

## Also included

Two tests missing since the review of `check`: the default of `--max`, and a comma in the file name of a GitHub annotation.

## Left to the builder

The exact wording of messages.
