# Modus 0.1 specification

Status: experimental draft. "Modus" is a working name and will change before any public release.

Modus is a writing convention for Markdown plus a small command line tool. A list item that starts with `@type` is a **statement**. A statement can name the files it depends on, and the tool reports the statement for review when those files change.

The key words MUST, MUST NOT, SHOULD and MAY are used as in RFC 2119.

## 1. Scope

Modus does three things:

1. It lets an author declare what kind of claim a list item makes (seven types).
2. It makes those statements findable without a language model (`query`, `export`).
3. It reports statements that should be reviewed, because watched files changed or a review date passed (`stale`).

Modus does not do the following, by design:

- It does not decide whether a statement is true. Every report means "review this", never "this is correct".
- It does not grant authority. `@must` and `@never` name the type of a statement. Whether a reader, human or agent, is bound by it is decided by the system that consumes the document, never by the document.
- It does not execute anything named in a document. The `check` field is carried as text and is never run. The only program the tool starts is `git`, to list files (section 7.2).
- It does not resolve contradictions between statements.
- It does not prevent prompt injection. See section 10.

## 2. Terms

- **Document**: one Markdown file.
- **Statement**: one annotated list item with its text and fields. It is the only unit of Modus.
- **Root**: the directory that watch patterns are relative to (section 7.2).
- **Evaluation date**: the calendar date used for `recheck` (section 7.4).

## 3. Opt-in line

A document is a Modus document only if its first non-blank line is:

```
<!-- modus 0.1 -->
```

- Spaces or tabs MAY surround the word `modus` and the version. Nothing else may be on the line.
- A UTF-8 byte order mark before the line is ignored.
- YAML front matter MAY precede the line: when the first line of the file is exactly `---`, everything through the next line that is exactly `---` or `...` is skipped.
- A document without the line MUST NOT be processed. It contains no statements and produces no diagnostics.
- A version other than `0.1` produces error E011 and no statements.

## 4. Recognising statements

Recognition is defined on lines, so that it can be implemented without a Markdown parser. It follows CommonMark closely for ordinary documents. Section 11 lists the known differences.

Lines end with LF or CRLF. Leading tabs are expanded to the next multiple of four columns before indentation is measured. The **indent** of a line is its number of leading spaces after that expansion.

### 4.1 Skipped regions

Lines in these regions never produce statements or fields:

- **Fenced code.** A fence opens on a line whose first non-space characters are three or more backticks or three or more tildes. For a backtick fence, the rest of the line MUST NOT contain a backtick. The fence closes on the next line that, with surrounding white space removed, consists only of the same character, at least as many times. An unclosed fence runs to the end of the document.
- **HTML comments.** A comment opens on a line whose first non-space characters are `<!--`. It closes on the first line that contains `-->` after that opening, which can be the same line.
- **Block quotes.** Any line whose first non-space character is `>`.

### 4.2 List item lines

A list item line is: indent, a marker, at least one space or tab, then the **content**.

- A marker is `-`, `*`, `+`, or one to nine digits followed by `.` or `)`.
- The **content column** of the item is indent + marker length + number of spaces after the marker. If more than four spaces follow the marker, one is counted.
- A marker with nothing after it is an empty list item. It takes part in nesting and has no content.
- A line that is a thematic break (three or more `-`, `*` or `_`, optionally separated by spaces, and nothing else) is not a list item line.

Open list items form a stack. For a list item line with indent *I*:

1. The **container** is the innermost open item whose content column is at most *I*. If there is none, the line is at top level and the container column is 0.
2. If *I* minus the container's content column is 4 or more, the line is not a list item. It is treated as a text line (section 4.4).
3. Otherwise every open item deeper than the container is closed, and the new item is opened inside the container.

### 4.3 Statements and fields

A list item is a **statement** when all of these hold:

- neither its container nor any item enclosing its container is a statement;
- its content starts with `@`, then one of the seven type names in lower case, then white space or the end of the line.

The **text** of a statement is the rest of the content after the type name, extended by continuation lines (section 4.4), with each line trimmed and the lines joined by one space. A statement with empty text is error E002 and is discarded.

A list item whose container is a statement is a **field** when its content is `key: value`, where `key` is one of the nine field names in lower case and is followed immediately by `:`. The value is the rest of the content, extended by continuation lines in the same way. The value is kept verbatim, including Markdown such as backticks.

Everything else below a statement is ordinary Markdown and is ignored: sub-items that are not fields, deeper nested lists, and further paragraphs.

Other content that starts with `@`:

| Content of the list item | Result |
| --- | --- |
| `@fact text` | statement |
| `@Fact text`, `@fact: text`, `@fact:text`, `@Fact:x` (a known type name with wrong case, or immediately followed by a colon, with or without white space after it) | error E001, not a statement |
| `@name text` where `name` is letters, digits, `_` or `-`, starts with a letter, and is not a type | warning W002, not a statement |
| `@name:text` where `name` is not a type (in any case) | ordinary text, no diagnostic |
| `@fact text` in an item directly below a statement | warning W006, ignored |
| `Source: x` directly below a statement (field name with wrong case) | warning W003, ignored |

### 4.4 Other lines

- A **blank line** ends the current paragraph. It does not close list items.
- A **block start** is a skipped region line, an ATX heading (`#` to `######` followed by white space or the end of the line), or a thematic break. It ends the current paragraph and closes every open item whose content column is greater than the line's indent.
- Any other line is a **text line**.
  - If a paragraph is open and no blank line has occurred since its last line, the text line continues that paragraph, whatever its indent. If the paragraph is a statement's text or a field's value, the line is appended to it.
  - Otherwise the text line closes every open item whose content column is greater than its indent and starts a new paragraph, which is never part of a statement's text or a field's value.

A list item line opens a paragraph with its content: the statement text for a statement, the field value for a field, and an uncaptured paragraph otherwise.

## 5. Types

| Type | Meaning | Family |
| --- | --- | --- |
| `fact` | The author asserts this as known. | knowledge |
| `guess` | The author believes this but has not verified it. | knowledge |
| `unknown` | The author does not know this. | knowledge |
| `want` | A preference or goal. | normative |
| `must` | A requirement. | normative |
| `never` | A prohibition. | normative |
| `decided` | A choice that was made among alternatives. | decision |

A statement has exactly one type. The type records what the author declared. `fact` is not evidence: a `fact` can be wrong, out of date or malicious.

Writing guide (not normative). When several types fit, take the first that applies:

1. Does it constrain what the reader does? `must` or `never`.
2. Was it chosen among alternatives? `decided`.
3. Is it a preference or goal? `want`.
4. Does the author not know it? `unknown`.
5. Does the author believe it without having verified it? `guess`.
6. Otherwise `fact`.

## 6. Fields

All fields are optional. Most statements SHOULD have none. Each field may appear once per statement (E003) and MUST have a value (E004).

| Field | Answers | Value |
| --- | --- | --- |
| `because` | Why? | free text |
| `source` | Where does this come from? | free text, usually a path or URL |
| `by` | Who declared or decided it? | free text; an unverified claim |
| `watch` | Which files, if changed, make this worth reviewing? | comma-separated patterns (7.1) |
| `pin` | Which content was it last reviewed against? | 12 to 64 lower-case hex digits (7.3) |
| `check` | How can it be verified again? | free text; never executed |
| `as_of` | On which date was it last reviewed? | `YYYY-MM-DD`, a real calendar date |
| `recheck` | How often should it be reviewed? | a positive whole number followed by `d`, for example `90d` |
| `until` | Under which condition does it stop holding? | free text; never evaluated |

Constraints:

- `recheck` requires `as_of` (E007). With a valid `as_of`, the interval MUST yield a due date within the four-digit year range, no later than `9999-12-31` (E006).
- `pin` requires `watch` (E009).
- `pin` and `as_of` SHOULD be written by the tool (`modus confirm`), not by hand.
- A `fact` with neither `source` nor `check` gets warning W001. A declared source does not make the statement verified.

## 7. Tracking

### 7.1 Watch patterns

The `watch` value is split on commas. Each pattern is trimmed, and one pair of surrounding backticks is removed. Authors SHOULD write patterns in backticks, because `*` is Markdown emphasis.

Patterns are relative to the root and use `/`. A leading `./` is ignored. A pattern MUST NOT be empty, start with `/`, contain `\`, or contain a `..` segment (E010). A pattern that ends with `/` means everything below that directory.

| Syntax | Matches |
| --- | --- |
| `*` | any run of characters inside one path segment |
| `?` | one character inside a path segment |
| `**` | any run of characters, across segments |
| `**/` at the start of a segment | zero or more whole directories |
| any other character | itself |

There are no character classes. A pattern must match the whole path. A pattern without wildcards names one file; it does not match a directory.

### 7.2 Root and file set

The root is, in order: the directory given with `--root`; else the nearest ancestor of the working directory that contains a `.git` entry; else the working directory.

Patterns are matched against the **file set**:

- If the root contains `.git` and `git` can be run: the files listed by `git ls-files --cached --others --exclude-standard`, that is, tracked files plus untracked files that are not ignored. The repository's configuration is untrusted input. An implementation MUST call git so that it starts no program named there; the reference implementation passes `-c core.fsmonitor=false` and sets `GIT_OPTIONAL_LOCKS=0`.
- Otherwise: every file below the root, except those inside a directory named `.git`.

In both cases only regular files that exist in the working directory count. Symbolic links are excluded. The document that contains a statement is never in that statement's own watch set, because writing the pin would change it. This is decided by the identity of the file, not by how its path was written on the command line: on a file system that ignores letter case, `docs/notes.md` and `docs/Notes.md` are the same document.

The two modes give the same result unless a pattern matches ignored files.

### 7.3 Content digest

For the files matched by a statement's patterns, sorted by path in byte order:

1. For each file, compute the SHA-256 of its bytes, written as 64 lower-case hex digits.
2. Build a manifest with one line per file: the file hash, two spaces, the path, LF.
3. The **digest** is the SHA-256 of the manifest, as 64 lower-case hex digits.

Equivalent shell, for files `a` and `b` in sorted order:

```sh
for f in a b; do printf '%s  %s\n' "$(sha256sum "$f" | cut -d' ' -f1)" "$f"; done | sha256sum | cut -d' ' -f1
```

File bytes are hashed as they are on disk. No line-ending normalisation is done.

A `pin` **matches** when it is a prefix of the digest. `modus confirm` writes the first 12 digits. A pin detects accidental drift. It is not a security feature.

### 7.4 States

Each statement gets one or more states. States report the need for review and never the truth of the statement.

From `watch`:

| State | Condition |
| --- | --- |
| `unchanged` | the pin matches the digest of the watched files |
| `changed` | the pin does not match |
| `indeterminate` | no pattern matches any file, or there is no `pin`, or `watch` or `pin` has an error |

From `recheck`, with due date = `as_of` + N days of the Gregorian calendar (section 6). A due date outside the `YYYY-MM-DD` range is invalid (E006); the state is `indeterminate` and no due date is reported:

| State | Condition |
| --- | --- |
| `scheduled` | the evaluation date is before the due date |
| `overdue` | the evaluation date is on or after the due date |
| `indeterminate` | `recheck` or `as_of` has an error |

A statement with neither `watch` nor `recheck` is `untracked`. A statement with both carries one state from each group, for example `changed` and `overdue`. A statement **needs review** when it is `changed`, `overdue` or `indeterminate`.

`unchanged` means only that the watched files did not change. It says nothing about anything outside those files.

The evaluation date is given with `--today`; the default is the current date in UTC. Given the same files and the same evaluation date, results MUST be identical.

### 7.5 Confirm

`modus confirm` records that someone reviewed a statement against the present state. It verifies nothing.

- For a statement with `watch`: write the first 12 digits of the current digest to `pin`. An existing `pin` line is rewritten in place. Otherwise a `pin` item is inserted directly after the `watch` item, with the same indentation and list marker.
- For a statement with `recheck`: set `as_of` to the evaluation date. If that date plus the existing interval would exceed `9999-12-31`, refuse the confirmation before writing any document. `--missing` never updates `as_of`, so its pin-only operation does not require this check.
- All other bytes of the document, including whitespace around existing `pin` and `as_of` values, their list markers, and their line endings, MUST be left untouched. When a `pin` is inserted, its line ending is that of the last line of the `watch` item. If the `watch` item ends at the end of the document without a line ending, insert a line separator of the last preceding line-ending style (LF if none), followed by the new `pin` item without a final line ending. The document retains whether it ended with a line ending.
- It is an error to confirm a line that does not start a statement, a statement that is not tracked, a statement with errors, or a statement whose `watch` matches no files.
- `FILE` in `FILE:LINE` MUST name a file. A directory is an error. `FILE` is relative to the working directory. When no file of that name exists there, it is read relative to the root, which is the form the tool prints in its reports.
- A call with several targets is checked as a whole before anything is written: when one target is refused, no document is changed. Every pin written by one call is computed from the files as they were before the call.
- `FILE:LINE` targets are read as lines of the document before the call. The locations printed for confirmed statements are lines of the document after it, so that they can be used in a following call.

`modus confirm --missing` writes pins only for statements that have `watch` and no `pin`. It never changes an existing pin and never changes `as_of`. There is deliberately no command that re-confirms every changed statement at once.

Because a confirmation is an ordinary line change, it shows up in code review as a statement by its author: "I reviewed this against the current files."

## 8. Diagnostics

Errors make `modus validate` exit with status 1. Warnings do not, unless `--strict` is given.

| Code | Meaning |
| --- | --- |
| E001 | malformed annotation: a type name with wrong case or a trailing colon |
| E002 | statement without text |
| E003 | duplicate field |
| E004 | field without a value |
| E005 | `as_of` is not a valid `YYYY-MM-DD` date |
| E006 | `recheck` is not a positive whole number of days, or with a valid `as_of` its due date would exceed `9999-12-31` |
| E007 | `recheck` without `as_of` |
| E008 | `pin` is not 12 to 64 lower-case hex digits |
| E009 | `pin` without `watch` |
| E010 | invalid watch pattern |
| E011 | unsupported version in the opt-in line |
| W001 | `fact` with neither `source` nor `check` |
| W002 | unknown annotation |
| W003 | field name with wrong case below a statement |
| W004 | a watch pattern matches no files |
| W005 | `watch` without `pin` |
| W006 | annotation directly below a statement, ignored |
| W007 | a code fence, or an HTML comment that is not closed on the same line, starts on a list marker line |

W004 and W005 depend on the file system. All other diagnostics depend only on the document.

W007 marks a common way to lose statements. Section 4.1 recognises a fence or a comment only at the start of a line, so in `- ` followed by a fence opener the region is not skipped. The line meant to close it is then read as an opener, and everything after it, to the end of the document, is skipped. W007 is reported at the list item line, for every list item whose content starts with a fence opener as defined in section 4.1, or with `<!--` and no `-->` later on that line.

A diagnostic is reported at the line of the list item it concerns: the field's line for field problems, the statement's line otherwise.

## 9. Commands

```
modus validate [--strict] [--format text|json] [paths...]
modus query    [--type T,...] [--state S,...] [--watching PATH,...] [--format text|json] [paths...]
modus stale    [--all] [--fail] [--format text|json|markdown] [paths...]
modus confirm  FILE:LINE [FILE:LINE...]
modus confirm  --missing [paths...]
modus export   [paths...]
```

Common flags: `--root DIR`, `--today YYYY-MM-DD`. Flags may appear before or after paths.

Paths are files or directories; the default is the working directory. Directories are searched recursively for `.md` and `.markdown` files. Directories named `.git`, `node_modules`, `vendor` and `testdata` are skipped during that search. A file named explicitly is always read. Reported paths are relative to the root.

Symbolic links: a path given through a symbolic link is resolved first, and the document is reported under its resolved path. A document whose resolved path lies outside the root is an error; nothing outside the root is read as a document or rewritten. Symbolic links met while searching a directory are skipped.

- `validate` prints diagnostics and a summary.
- `query` lists statements. `--type` and `--state` each take a comma-separated list; a statement must match one value of each given filter.
- `query --watching` answers "which statements depend on this file?" before the file is changed. It takes a comma-separated list of paths and keeps the statements that have a `watch` pattern matching at least one of them.
  - A path is read like a path argument: relative to the working directory, or absolute. It is matched in its root-relative form. A path outside the root is an error.
  - A path need not exist. The question is about the patterns, so a file that is about to be created can be asked about.
  - A path that is an existing directory stands for every file of the file set (section 7.2) below it.
  - The document that contains a statement never matches that statement, as in section 7.2.
  - Statements without `watch` are never listed. Rules that apply everywhere are usually untracked; list them with `--type must,never`.
- `stale` lists statements that need review and a summary. `--all` lists every statement. `--fail` makes the exit status 1 when at least one statement needs review, or when a document read by the command has an error. An error (section 8) drops a statement or a whole document, so `stale` cannot report on it; `stale` therefore states the number of errors after its summary whenever there are any. `--format markdown` prints a table suited to a pull request comment or a CI job summary.
- `confirm` is described in section 7.5.
- `export` prints every statement, with tracking and diagnostics, as JSON.

Exit status: 0 success; 1 findings (`validate` with errors, or `stale --fail` with statements to review or with errors); 2 usage or I/O error.

Text and Markdown output MUST NOT pass control characters from documents or file names through unchanged, because they can hide or rewrite what a terminal or a renderer shows. Line feed and tab are kept. Other characters below U+0020, U+007F to U+009F and bytes that are not valid UTF-8 are written as `\xNN`; the direction marks and overrides U+200E, U+200F, U+202A to U+202E and U+2066 to U+2069 are written as `\uNNNN`. JSON output carries the original text, escaped by the JSON rules.

### 9.1 JSON

A statement:

```json
{
  "file": "AGENTS.md",
  "line": 13,
  "type": "fact",
  "text": "Backups are encrypted at rest.",
  "fields": {
    "source": "./audits/2026-q2-security.md",
    "watch": "`infra/backup/**`, `terraform/storage.tf`",
    "pin": "3d728729058f"
  },
  "tracking": {
    "states": ["unchanged"],
    "pin": "3d728729058f",
    "digest": "3d728729058f…(64 hex digits)",
    "matched": 2
  }
}
```

All statement members shown outside `tracking` and the `tracking` object itself are required in command results. `file` is a root-relative path, `line` is a 1-based integer, `type` is one of the seven types and `text` is the statement text. `fields` is an object mapping field names to their parsed string values (section 4.3), or `{}` if there are none. It includes invalid field values that were retained by parsing.

Members of `tracking`:

| Member | Type | Presence |
| --- | --- | --- |
| `states` | array of state strings | always, in watch-then-calendar order, without duplicates; `untracked` alone if neither mechanism applies |
| `pin` | string | when `watch` is present and the parsed `pin` value is nonempty, including an invalid value |
| `digest` | string of 64 lower-case hex digits | when `watch` and `pin` have no errors and the watch set contains at least one file, even if no pin has been recorded |
| `matched` | positive integer | with `digest`, the number of distinct files in the watch set |
| `due` | `YYYY-MM-DD` | when `recheck` is present and `as_of` and `recheck` have no errors; the calculated date as described in section 7.4 |
| `reason` | string | when a state is `indeterminate`; if both mechanisms are indeterminate, their reasons are joined by `; ` in watch-then-calendar order |

Optional members are omitted when absent, rather than set to `null`, an empty string or zero.

A diagnostic: `{"file": "...", "line": 3, "code": "E001", "severity": "error", "message": "..."}`. All five members are required. `file` and `line` have the same form as in a statement; `code` is a diagnostic code from section 8, `severity` is `error` or `warning`, and `message` is human-readable text.

Command results:

| Command | JSON result |
| --- | --- |
| `validate --format json` | object with `documents` (number of opted-in documents), `skipped` (number of documents without opt-in), `statements` (number of retained statements), `errors` and `warnings` (diagnostic counts), and `diagnostics` (array of diagnostics) |
| `query --format json` | array of matching statement objects, after applying all specified filters |
| `stale --format json` | object with `today` (evaluation date), `statements` (array of statements needing review, or all statements with `--all`), and `summary` (object described below) |
| `export` | object with `modus` (`"0.1"`), `today` (evaluation date), `documents` (array of opted-in document paths), `statements` (array of all retained statements), and `diagnostics` (array of all diagnostics) |

The `stale` summary always has these integer members: `statements` (all retained statements), `needs_review` (distinct statements needing review), `errors` (error diagnostics), and one count per state: `changed`, `overdue`, `indeterminate`, `unchanged`, `scheduled`, `untracked`. A statement carrying two states contributes to both state counts but at most once to `needs_review`. The summary covers all retained statements, regardless of `--all`. The error count includes errors for documents or statements that could not be retained. Every count is included, including zero. Evaluation dates (`today`) are `YYYY-MM-DD`. All result members listed above are required, and empty arrays are `[]` (never `null`). Findings still produce the normal JSON result and the exit status specified in section 9; usage or I/O errors are reported to standard error.

Document paths are unique and sorted by path in byte order. Statements are sorted by file path in byte order, then by increasing source line; `query` and `stale` preserve that order when filtering. Diagnostics are sorted by file path in byte order, then by increasing source line, then by code in byte order. Diagnostics tied on all three keys retain encounter order. The order of members in a JSON object and its whitespace are not part of the format; consumers use member names. Array order is part of the format.

## 10. What Modus does not protect against

- **Authority.** Anyone who can write a file can write `@must`. A consumer MUST NOT treat a statement as an instruction because of its type. Which documents are trusted, and for what, is the consumer's policy.
- **Identity.** `by` is unverified text. Output SHOULD present it as a claim.
- **False confidence.** A typed, sourced statement looks more reliable than prose and is not. Tools MUST NOT label a statement "verified", "true" or "fresh".
- **False completeness.** `modus query --type must,never` returns the rules that were annotated. Rules written as plain prose are not found. Results are deterministic for what is annotated and say nothing about what is not.
- **Watch scope.** A statement is flagged only when a watched file changes. A claim about everything ("all endpoints require authentication") cannot be covered by a path list: a new file elsewhere can falsify it silently. A pattern that is too wide flags the statement on unrelated changes.
- **Silencing.** Updating `pin` or `as_of` without reviewing hides a finding. The edit is visible in review; nothing else prevents it.
- **Prompt injection.** A language model reads all text it is given. Modus does not change that.
- **What git does.** In a git work tree the tool runs `git ls-files`. It switches off the one configuration key known to start a program during that call (`core.fsmonitor`). Other behaviour of the installed git, and of future git versions, is outside Modus's control. On a tree whose `.git` directory you do not trust, set `--root` to a directory without `.git`, or run where `git` is not on the `PATH`; both select the plain file walk.

An optional trust profile, based on signed commits and a per-type policy of who may write which statements, is described in `docs/ROADMAP.md`. It is not part of 0.1.

## 11. Known differences from CommonMark

These are consequences of the line-based rules. A conforming implementation follows this specification, not CommonMark, where they differ.

- The annotation must be on the same line as the list marker. `-` on one line followed by an indented `@fact …` line is not a statement.
- `- - @fact x` (a list inside a list on one line) is not a statement.
- A fence or an HTML comment that starts on the list marker line (`- ` followed by three backticks, or by `<!--`) is not a skipped region. CommonMark treats it as a code block or comment inside the item. Statements after it can be lost; warning W007 marks the line.
- An ordered item with a number other than 1 directly after a paragraph line, with no blank line, is recognised as a list item. CommonMark treats it as paragraph text.
- A fence that opens inside a list item and is never closed runs to the end of the document. In CommonMark it ends with the list item.
- A line with a fence opener indented four or more columns at top level is treated as a fence. In CommonMark it is indented code.
- List items inside raw HTML blocks other than comments (for example between `<div>` and `</div>` without blank lines) are recognised. CommonMark treats them as HTML.
- Setext heading underlines are not recognised.
- A `>` line is skipped wherever it appears; block quote laziness is not modelled, which matters only for paragraph text.

## 12. Open questions

- **`pin` or commit reference.** 0.1 pins a content digest. An alternative is a commit id (`revision`). The digest survives rebase, squash merge and shallow clones and needs no history; the commit id can say what changed and when. Undecided between the two design groups.
- **Line endings.** A checkout that converts line endings changes file bytes and therefore digests. Repositories that mix platforms need `.gitattributes`, or the digest needs a normalisation rule.
- **Watching Modus documents.** If statement A watches document B, every `confirm` in B changes B and flags A.
- **Type set.** Whether two people assign the same type to the same sentence has not been measured.
- **The `scheduled` state** was added by the reference implementation, because a statement with only `recheck` and a future due date had no name.
- **Name.** "Modus" collides with existing projects in the same field.

## Appendix: example

````markdown
<!-- modus 0.1 -->

# Payment Gateway

## Architecture

- @decided PostgreSQL is the primary database.
  SQLite may be used for local development.
  - because: Strong transactional consistency.
  - by: Architecture team
  - until: Multi-region writes are required.

- @fact Backups are encrypted at rest.
  - source: ./audits/2026-q2-security.md
  - watch: `infra/backup/**`, `terraform/storage.tf`
  - pin: 3d728729058f
  - check: Read the encryption block in the storage module.

- @fact Our payment provider settles in two business days.
  - source: https://provider.example/docs/settlement
  - as_of: 2026-10-01
  - recheck: 90d

## Performance

- @guess The system sustains 10,000 TPS.
- @unknown Maximum sustainable connection count.

## Rules

- @must Every transaction is idempotent.
- @never Commit API credentials.
- @want Keep external dependencies to a minimum.

## Handoff

The retry mechanism is half done; continue with provider-specific backoff.
````
