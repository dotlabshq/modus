# Modus

**English** | [Türkçe](README.tr.md)

Typed, trackable statements in Markdown. Experimental; "Modus" is a working name.

Code changes. The documents that describe the code do not notice. Modus lets a single sentence in a Markdown file name the files it depends on, and tells you to review that sentence when those files change.

It needs no language model and no service. It is one command line tool that reads Markdown files and the working directory.

## The idea in one example

A normal `ARCHITECTURE.md` says:

```markdown
- The API listens on port 8080.
```

Someone changes the port in `server/config.go`. The sentence is now wrong, and nothing tells anyone.

With Modus the same line says what kind of claim it is and which file it depends on:

```markdown
<!-- modus 0.1 -->

- @fact The API listens on port 8080.
  - watch: `server/config.go`
  - pin: 532c77150204
```

When `server/config.go` changes, the tool reports the sentence:

```
$ modus stale
CHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253
```

The file is still ordinary Markdown. It renders as a nested list everywhere, with or without the tool.

## How it works

1. **You annotate.** A list item that starts with `@fact`, `@must` or one of five other words is a *statement*.
2. **You point at files.** A `watch:` sub-item lists the files the statement depends on.
3. **The tool records a fingerprint.** `modus confirm` hashes the watched files and writes the first 12 digits of the hash as `pin:`.
4. **The tool compares.** `modus stale` hashes the files again. If the result no longer starts with the pin, the statement is `changed`.
5. **A person reviews.** You read the sentence, fix it if it is wrong, and run `modus confirm` again. That writes the new pin, and the change shows up in code review as a normal one-line diff.

Modus never decides whether a sentence is true. Every report means "review this".

## Install

macOS (Apple Silicon and Intel) and Linux (x86-64 and ARM64):

```sh
curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | sh
```

Windows (x86-64 and ARM64), in PowerShell:

```powershell
irm https://github.com/dotlabshq/modus/releases/latest/download/install.ps1 | iex
```

The script downloads the binary for your system from the [latest release](https://github.com/dotlabshq/modus/releases/latest), compares it with the release's `SHA256SUMS`, and puts it in `~/.local/bin`, on Windows in `%LOCALAPPDATA%\Programs\modus`. It installs nothing when the checksum differs. It needs no administrator rights and does not change your `PATH`; when the directory is not on it, the script prints what to add. If the releases page is still empty, [build from source](#build).

- **Update:** run the same command again.
- **Remove:** delete the `modus` file (`modus.exe` on Windows). Nothing else was written.
- **Settings**, as environment variables: `MODUS_VERSION` (such as `0.1.0`; the default is the latest release) and `MODUS_INSTALL_DIR`. For example:

  ```sh
  curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | MODUS_VERSION=0.1.0 MODUS_INSTALL_DIR="$HOME/bin" sh
  ```

- **Without a script:** download the file for your system and `SHA256SUMS` from the releases page, compare the checksum, rename the file to `modus` and make it executable. The binaries are not signed by Apple or Microsoft, so a copy downloaded with a browser may be blocked until you allow it.

The checksum catches a damaged download. It comes from the same place as the binary, so it does not protect you if the release itself was replaced.

**Line endings on Windows.** A pin covers the exact bytes of a file. Git for Windows often converts line endings to CRLF at checkout, and then the same file gives another pin than on macOS or Linux, so `modus stale` reports statements whose files nobody changed. A repository used on several systems should turn the conversion off in `.gitattributes`:

```gitattributes
* text=auto eol=lf
```

## Build

Go 1.21 or later, no other dependencies.

```sh
go build -o modus ./cmd/modus
go test ./...
```

Put the `modus` binary on your `PATH`, or call it with its full path.

## Use it with a coding agent

**The short way: give the agent one link.** Say this in your project:

> From now on we use Modus in this project. Install it if it is missing. The details are here: https://raw.githubusercontent.com/dotlabshq/modus/main/docs/AGENT-SETUP.md

The agent installs the tool and the skill if they are missing, shows you a plan for the project, and writes the statements, the section in `AGENTS.md` and the CI step after you approve. It does not commit. The page is [`docs/AGENT-SETUP.md`](docs/AGENT-SETUP.md); read it first if you want to know what the agent is told.

**The same by hand** takes three steps: install the tool, give the agent the skill, and say in the repository that Modus is in use.

**1. Install `modus`** as described [above](#install). Check that the agent can find it: `modus version`.

**2. Give the agent the skill.** [`skills/modus/SKILL.md`](skills/modus/SKILL.md) explains what the types mean, what to run before and after a change, and what the agent must not do. For Claude Code, for all your projects:

```sh
mkdir -p ~/.claude/skills/modus
curl -fsSL https://raw.githubusercontent.com/dotlabshq/modus/main/skills/modus/SKILL.md -o ~/.claude/skills/modus/SKILL.md
```

For one repository only, put the file at `.claude/skills/modus/SKILL.md` in it and commit it. For another agent that reads `SKILL.md` files, put it in that agent's skills directory. An agent without skills can work from step 3 alone.

**3. Tell the agent in the repository.** Add this to the file your agent reads at the start, such as `AGENTS.md` or `CLAUDE.md`:

```markdown
## Modus

Some Markdown files here start with `<!-- modus 0.1 -->`. Their statements
(`@fact`, `@must`, `@never`, `@decided`, ...) name the files they depend on.

- Before a work plan, run `modus query --type must,never,decided` and
  `modus query --watching <files to change>`. Put the result in the plan.
- After the change, run `modus stale`. Read every statement it lists against
  the code. Correct it if it is wrong, then run `modus confirm FILE:LINE`.
- Before a push, `modus validate && modus stale --fail` must be clean.
- Never confirm a statement you did not read, and never edit `pin` by hand.
- Do not rewrite a `@must`, `@never` or `@decided`. Ask first.
- At the end, say which statements you confirmed, corrected or left open.
```

### When to run what

| Moment | What the agent does |
| --- | --- |
| Before a work plan | `modus query --type must,never,decided` and `modus query --watching <files to change>`. The plan names the rules it follows and the statements it will flag. |
| After a change | `modus stale`. Review each listed statement, correct it or confirm it. |
| Before a push | `modus validate && modus stale --fail`. Code, corrected sentences and new pins go into the same commit. |
| In CI | The same check, see [In CI](#in-ci). An agent can forget a rule; CI does not. |

### What to say to the agent

Something you say in a conversation ends with it. The link above makes Modus a lasting part of the project, because the agent writes the rules into `AGENTS.md`.

To try it first without touching existing files:

> Use the modus skill. Read AGENTS.md and the code, and write the claims that depend on particular files as Modus statements in a new file, AGENTS.modus.md. Do not change existing files. Check every sentence against the code before you write its first pin. List the places where AGENTS.md is already wrong. Do not commit.

A separate file lets you try Modus without touching your documents. You can also annotate an existing document in place; then ask for that instead.

For everyday work, step 3 is enough. To be explicit:

> Before you start, use modus to find the rules and statements that depend on the files you will change. When you are done, review what `modus stale` lists and tell me what you confirmed and what you corrected.

To review the documents without changing code:

> Run `modus stale`. For each statement, tell me whether it still matches the code and why. Do not confirm anything yet.

### What stays your job

A new `pin` in the diff means "I read this sentence against the current files". When an agent wrote it, that is the agent's claim. Look at those lines in review, above all when the sentence itself did not change.

## Walkthrough

This takes five minutes and shows every command. All output below is copied from a real run with `--today 2026-11-27`.

### 1. Make a small project

```sh
mkdir -p demo/server demo/deploy && cd demo
printf 'package server\n\nconst Port = 8080\n' > server/config.go
printf 'FROM alpine:3.20\n' > deploy/Dockerfile
```

Create `ARCHITECTURE.md`:

```markdown
<!-- modus 0.1 -->

# Architecture

- @fact The API listens on port 8080.
  - source: server/config.go
  - watch: `server/config.go`
- @fact The image is based on Alpine.
  - watch: `deploy/**`
- @fact Our provider settles in two business days.
  - source: https://provider.example/docs/settlement
  - as_of: 2026-10-01
  - recheck: 90d
- @decided PostgreSQL is the primary database.
  - because: Strong transactional consistency.
  - until: Multi-region writes are required.
- @guess The system sustains 10,000 TPS.
- @unknown Maximum sustainable connection count.
- @must Every transaction is idempotent.
- @never Commit API credentials.
- @want Keep external dependencies to a minimum.
```

The first line, `<!-- modus 0.1 -->`, switches Modus on for this file. Files without it are ignored.

### 2. Check the syntax

```
$ modus validate
ARCHITECTURE.md:7: warning W005: watch without pin; run: modus confirm ARCHITECTURE.md:5
ARCHITECTURE.md:8: warning W001: unsupported fact: no source and no check
ARCHITECTURE.md:9: warning W005: watch without pin; run: modus confirm ARCHITECTURE.md:8

1 document, 9 statements, 0 errors, 3 warnings
```

- **W005**: two statements watch files but have no fingerprint yet.
- **W001**: a `@fact` gives neither a `source` nor a `check`, so a reader cannot tell where it comes from.

### 3. Record the first fingerprints

```
$ modus confirm --missing
confirmed ARCHITECTURE.md:5  pin 532c77150204
confirmed ARCHITECTURE.md:9  pin 2e3e6b8fd57a
```

The tool added one line under each `watch`, and changed nothing else. The second statement moved from line 8 to line 9, because a line was added above it:

```markdown
- @fact The API listens on port 8080.
  - source: server/config.go
  - watch: `server/config.go`
  - pin: 532c77150204
```

### 4. See the state of every statement

```
$ modus stale --all
UNCHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files unchanged: `server/config.go` (1 file)
UNCHANGED  ARCHITECTURE.md:9  @fact The image is based on Alpine.
    watched files unchanged: `deploy/**` (1 file)
SCHEDULED  ARCHITECTURE.md:12  @fact Our provider settles in two business days.
    next review due 2026-12-30
UNTRACKED  ARCHITECTURE.md:16  @decided PostgreSQL is the primary database.
UNTRACKED  ARCHITECTURE.md:19  @guess The system sustains 10,000 TPS.
UNTRACKED  ARCHITECTURE.md:20  @unknown Maximum sustainable connection count.
UNTRACKED  ARCHITECTURE.md:21  @must Every transaction is idempotent.
UNTRACKED  ARCHITECTURE.md:22  @never Commit API credentials.
UNTRACKED  ARCHITECTURE.md:23  @want Keep external dependencies to a minimum.

9 statements: 2 unchanged, 1 scheduled, 6 untracked
0 statements need review.
```

Without `--all`, `modus stale` lists only the statements that need review, so here it prints just the two summary lines.

### 5. Change the code

```sh
sed -i 's/8080/9090/' server/config.go      # macOS: sed -i '' 's/8080/9090/' server/config.go
```

```
$ modus stale
CHANGED  ARCHITECTURE.md:5  @fact The API listens on port 8080.
    watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253

9 statements: 1 changed, 1 unchanged, 1 scheduled, 6 untracked
1 statement needs review.
```

The Alpine statement is not reported, because nothing under `deploy/` changed. That is the point of tracking single statements, not whole documents.

### 6. Review and confirm

Read the sentence. It is wrong now, so edit it to say 9090. Then record that you reviewed it:

```
$ modus confirm ARCHITECTURE.md:5
confirmed ARCHITECTURE.md:5  pin b66bb84eb253

$ modus stale
9 statements: 2 unchanged, 1 scheduled, 6 untracked
0 statements need review.
```

`confirm` takes `FILE:LINE`, the location `stale` printed. There is deliberately no command that confirms every changed statement at once: a confirmation is meant to be a decision per sentence.

### 7. Review by date

The provider statement cannot be tied to a file, so it uses a date instead. `as_of: 2026-10-01` plus `recheck: 90d` gives a due date of 2026-12-30. After that date:

```
$ modus stale --today 2027-01-05
OVERDUE  ARCHITECTURE.md:12  @fact Our provider settles in two business days.
    review was due 2026-12-30 (6 days ago)

9 statements: 1 overdue, 2 unchanged, 6 untracked
1 statement needs review.
```

`modus confirm ARCHITECTURE.md:12` sets `as_of` to today and starts the 90 days again.

### 8. Find statements

```
$ modus query --type must,never
ARCHITECTURE.md:21  @must     Every transaction is idempotent.
ARCHITECTURE.md:22  @never    Commit API credentials.
```

`--state` filters by tracking state, for example `modus query --state changed,overdue`. `modus export` prints everything as JSON for other tools.

### 9. Ask before you change a file

`stale` tells you what a change made unreliable after the fact. `query --watching` answers the same question beforehand: which statements depend on this file?

```
$ modus query --watching server/config.go
ARCHITECTURE.md:5  @fact     The API listens on port 8080.

$ modus query --watching deploy/compose.yaml
ARCHITECTURE.md:9  @fact     The image is based on Alpine.
```

The second file does not exist yet. The answer comes from the pattern `deploy/**`, so you can ask about a file you are about to create. A directory stands for every file below it. This is the query a coding agent runs before it edits: it gets the sentences it must keep true.

The repository also ships a ready-made example in `testdata/demo`. Copy it before you try it, because `confirm` rewrites files:

```sh
cp -r testdata/demo /tmp/demo && cd /tmp/demo && modus stale --all
```

## Writing statements

### The seven types

A statement is a list item whose text starts with `@` and one of these words, in lower case:

| Type | Use it for | Example |
| --- | --- | --- |
| `@fact` | something you assert as known | `- @fact Backups are encrypted at rest.` |
| `@guess` | something you believe but have not verified | `- @guess The system sustains 10,000 TPS.` |
| `@unknown` | something you do not know | `- @unknown Maximum sustainable connection count.` |
| `@must` | a requirement | `- @must Every transaction is idempotent.` |
| `@never` | a prohibition | `- @never Commit API credentials.` |
| `@want` | a preference or goal | `- @want Keep external dependencies to a minimum.` |
| `@decided` | a choice made among alternatives | `- @decided PostgreSQL is the primary database.` |

When several fit, take the first that applies:

1. Does it constrain what the reader does? `@must` or `@never`.
2. Was it chosen among alternatives? `@decided`.
3. Is it a preference or goal? `@want`.
4. Do you not know it? `@unknown`.
5. Do you believe it without having verified it? `@guess`.
6. Otherwise `@fact`.

The type records what the author declared. A `@fact` can still be wrong or out of date.

### Fields

Fields are sub-items directly below a statement, written `key: value`. All are optional, and most statements need none.

| Field | Answers | Example |
| --- | --- | --- |
| `because` | Why? | `- because: Providers retry webhooks.` |
| `source` | Where does this come from? | `- source: ./audits/2026-q2-security.md` |
| `by` | Who declared or decided it? | `- by: Architecture team` |
| `watch` | Which files, if changed, make this worth reviewing? | ``- watch: `infra/backup/**`, `terraform/storage.tf` `` |
| `pin` | Which content was it last reviewed against? | `- pin: 532c77150204` (written by the tool) |
| `check` | How can it be verified again? | `- check: Read the encryption block in the storage module.` |
| `as_of` | On which date was it last reviewed? | `- as_of: 2026-10-01` (updated by the tool) |
| `recheck` | How often should it be reviewed? | `- recheck: 90d` |
| `until` | Under which condition does it stop holding? | `- until: Multi-region writes are required.` |

`check`, `source` and `until` are plain text. The tool never runs, opens or evaluates them.

### Watch patterns

Patterns are relative to the root of the repository and separated by commas. Write them in backticks, because `*` is emphasis in Markdown.

| Pattern | Matches |
| --- | --- |
| `` `server/config.go` `` | that one file |
| `` `server/*.go` `` | `.go` files directly in `server/` |
| `` `server/**` `` or `` `server/` `` | everything below `server/` |
| `` `**/*.sql` `` | every `.sql` file at any depth, including the top level |
| `` `docs/??.md` `` | `docs/en.md`, `docs/tr.md` |

There are no character classes such as `[a-z]`. A pattern may not start with `/` or contain `..`.

A good `watch` is narrow. Too wide, and the statement is reported on unrelated changes. A claim about everything ("all endpoints require authentication") cannot be covered by a path list, because a new file elsewhere can make it false.

### Rules the tool follows when reading

- The opt-in line `<!-- modus 0.1 -->` must be the first non-blank line. YAML front matter may come before it.
- The annotation must be on the same line as the list marker (`-`, `*`, `+`, `1.` or `1)`).
- Long text may continue on the following lines.
- Fields must be list items directly below the statement.
- Statements do not nest. An `@fact` below another statement is ignored with a warning.
- Fenced code blocks, HTML comments and block quotes are skipped, so examples inside them are not read as statements.
- `@Fact` and `@fact:` are errors (E001). An unknown word such as `@todo` is a warning (W002).

```
$ modus validate BAD.md
BAD.md:3: error E001: malformed annotation @Fact: write @fact (lower case, no colon)
BAD.md:4: warning W002: unknown annotation @todo is not a Modus type
BAD.md:5: warning W001: unsupported fact: no source and no check
```

One pitfall: do not start a code fence on the list marker line itself (a line that reads `- ` followed by three backticks). The tool does not treat that as a fence, and it then misreads the closing fence and skips the rest of the file. Put the fence on its own line. `modus validate` marks such a line with warning W007.

## States

`modus stale` gives each statement one state from its `watch`, one from its `recheck`, or `untracked`.

| State | Meaning | Needs review |
| --- | --- | --- |
| `unchanged` | the watched files match the pin | no |
| `changed` | the watched files no longer match the pin | yes |
| `scheduled` | the review date is in the future | no |
| `overdue` | the review date is today or in the past | yes |
| `indeterminate` | cannot tell: no pin yet, no file matches, or a field has an error | yes |
| `untracked` | the statement has neither `watch` nor `recheck` | no |

`unchanged` means only that the watched files did not change. It says nothing about files outside the pattern.

## Commands

| Command | Purpose |
| --- | --- |
| `modus validate [paths]` | Report syntax and field problems. Exit 1 on errors; `--strict` also fails on warnings. |
| `modus query --type T --state S [paths]` | List statements by type and tracking state. |
| `modus query --watching PATH,... [paths]` | List statements whose `watch` matches the given files, before you change them. |
| `modus stale [paths]` | List statements that need review. `--all` lists every statement. `--fail` exits 1 when any need review or a document has errors. |
| `modus confirm FILE:LINE` | Record that a statement was reviewed against the current files. |
| `modus confirm --missing [paths]` | Write the first pin for statements that have `watch` and no `pin`. |
| `modus export [paths]` | Everything as JSON. |

- **Paths** are Markdown files or directories. The default is the current directory. Directories named `.git`, `node_modules`, `vendor` and `testdata` are skipped unless you name them.
- **`--root DIR`** sets the directory that watch patterns are relative to. The default is the enclosing git work tree, else the current directory.
- **`--today YYYY-MM-DD`** sets the date used for `recheck`. The default is today in UTC.
- **`--format`** is `text` or `json`; `stale` also accepts `markdown`.
- **Exit status**: 0 success, 1 findings (`validate` with errors, `stale --fail` with statements to review), 2 usage or I/O error.

Run `modus help` for the full list.

## In CI

`modus stale --fail` exits with 1 when a statement needs review. A pull request that changes a watched file must then either update the sentence or confirm it, in the same pull request.

```yaml
- name: Install modus
  run: |
    curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | MODUS_VERSION=0.1.0 MODUS_INSTALL_DIR="$RUNNER_TEMP/modus" sh
    echo "$RUNNER_TEMP/modus" >> "$GITHUB_PATH"

- name: Validate Modus documents
  run: modus validate

- name: Report statements that need review
  if: always()
  run: modus stale --format markdown >> "$GITHUB_STEP_SUMMARY"

- name: Fail on statements that need review
  run: modus stale --fail
```

`--format markdown` prints a table suited to a job summary or a pull request comment:

```markdown
### Modus: 1 statement needs review

| State | Statement | Location | Detail |
| --- | --- | --- | --- |
| changed | `@fact` The API listens on port 8080. | `ARCHITECTURE.md:5` | watched files changed: `server/config.go` (1 file); pin 532c77150204, now b66bb84eb253 |

_Modus reports that a statement should be reviewed. It does not decide whether the statement is true._
```

This repository's own workflow, which builds the tool instead of installing it, is in `.github/workflows/ci.yml`.

## How the pin is computed

The pin is a prefix of a SHA-256 digest over the watched files, so it does not depend on git history. It survives a rebase or a squash merge, and it works in a directory that is not a git repository.

1. Take the files the patterns match, sorted by path.
2. Hash each file with SHA-256.
3. Write one line per file: the hash, two spaces, the path.
4. Hash that list with SHA-256. The pin is the first 12 digits.

You can reproduce it in a shell, here for the two files `a` and `b`:

```sh
for f in a b; do printf '%s  %s\n' "$(sha256sum "$f" | cut -d' ' -f1)" "$f"; done | sha256sum | cut -d' ' -f1
```

On macOS use `shasum -a 256` in place of `sha256sum`.

In a git repository the tool considers tracked files and untracked files that are not ignored. Elsewhere it considers every file below the root. Symbolic links are left out, and so is the document that holds the statement.

## What it is not

- It does not decide whether a statement is true. It reports that a statement should be reviewed.
- It does not give a statement authority. `@must` is a type, not a command to whoever reads it. Anyone who can write the file can write `@must`.
- It does not run anything named in a document, and it does not stop prompt injection. The only program it starts is `git`, to list files.
- It does not find rules written as plain prose. `modus query --type must,never` returns only what was annotated.
- Updating a `pin` without reading the sentence hides the finding. The edit is visible in review; nothing else prevents it.

Read `SPEC.md` section 10 before relying on it for anything.

## Status

This is a research prototype.

- **Unmeasured.** Whether statement-level tracking catches stale documentation at a useful rate, with a tolerable number of false alarms and a tolerable upkeep cost, is not known. `docs/EXPERIMENT.md` describes how to measure it. If the result is poor, the project should stop.
- **Known defects.** An independent test pass found 1 critical, 13 major and 9 minor defects, and 30 gaps in the specification. The critical one and seven major ones are fixed; the rest are open. See `docs/TEST-REPORT.md`. The one a user is most likely to meet:
  - On macOS, file names with decomposed accents give a different pin inside and outside a git repository.
- **Platforms.** The tests run on Linux, macOS and Windows for every change.
- **No `go install` yet.** The Go module is named `modus`, which is not a path Go can download. Use the install script or build from a checkout.

## Layout

| Path | Content |
| --- | --- |
| `SPEC.md` | The format and the tool's behaviour. Normative. |
| `AGENTS.md` | Rules and open questions for this project, written in Modus. |
| `docs/ROADMAP.md` | What is in 0.1, what is proposed next, what is excluded. |
| `docs/TESTING.md` | Task brief for an independent tester, human or AI agent. |
| `docs/TEST-REPORT.md` | Result of the first independent test pass. |
| `docs/AGENT-SETUP.md` | The page to give a coding agent: installs what is missing and adds Modus to a project. |
| `docs/EXPERIMENT.md` | The experiment that decides whether the project continues. |
| `skills/modus/SKILL.md` | Instructions for a coding agent working in a repository that uses Modus. |
| `install.sh`, `install.ps1` | Install scripts, published with each release by `.github/workflows/release.yml`. |
| `cmd/modus`, `internal/` | The reference implementation. |
| `testdata/conformance` | Parsing cases with hand-written expected results. |
| `testdata/tracking` | A fixture repository with digests computed by `sha256sum`. |
| `testdata/demo` | A small made-up repository to try the tool on. |

## License

MIT, see [`LICENSE`](LICENSE).

## Translations

`README.md` is the reference text. A translation is a file named `README.<language code>.md` next to it, linked from the line under the title of every README. Example output stays in English, because that is what the tool prints.
