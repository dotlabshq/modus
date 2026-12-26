# Test report: Modus 0.1

Independent test pass following `docs/TESTING.md`. clave item #198.

## 1. Summary

- **Date**: 2026-11-27.
- **Platform**: macOS (Darwin 27.0, arm64, APFS, case-insensitive), Go 1.27.0, git present. This is the first run on a platform other than Linux.
- **What was run**:
  - the smoke table in `TESTING.md` section 2;
  - areas A to G of section 3, split between three testers working in parallel;
  - every finding below re-run by the reviewer before it was written down.
- **Inputs**: all runs used copies in a scratch directory. Expected results were derived from `SPEC.md` by hand before running the tool; digests were recomputed with `shasum -a 256` in the section 7.3 manifest form.
- **Smoke table**: all 7 rows match the expected output and exit codes.
- **Existing tests**: `go vet ./...`, `go test ./...` and the 16 original conformance cases pass. `testdata/tracking` agrees with its `expected.json` and with `shasum`.

| Severity | Count |
| --- | --- |
| critical | 1 |
| major | 13 |
| minor | 9 |
| spec | 30 |

**Fixed since this report** (clave item #200): C1, M1, M2, M3 and M4. The findings below describe the behaviour before the fix; each has a regression test in `internal/cli/cli_test.go`, and `SPEC.md` sections 7.2, 7.5, 9 and 10 now state the rule. The order dependence in m6 is gone as a side effect of M2.

**Also fixed** (clave item #203): m1 and S22 (`confirm` accepts the root-relative path that `stale` prints), m2 (control characters are escaped in text and Markdown output), S26 (`stale` states validation errors and `--fail` fails on them). S1 is not changed in behaviour, but `validate` now warns with W007 and section 11 lists the difference (S30). Cases 51, 52 and 72 gained that warning in their expected results.

**Fixed later:** M9 (a known type followed by a colon without a space is reported), M6 (`confirm` keeps every byte outside the values it writes), and M5 with S18 (a `recheck` whose due date would pass `9999-12-31` is error E006, and `confirm` refuses to create one; clave item #317). Findings not named in these three paragraphs were not re-examined here and count as open.

Commands below use `modus` for the built binary. Each input starts with the opt-in line `<!-- modus 0.1 -->` and a blank line, so a statement written third is on line 3.

## 2. Findings

### Critical

**C1. `git ls-files` runs a program named in the scanned repository's git config.** Sections 1, 10.
- Setup: a git repository with `git config core.fsmonitor /path/hook.sh`, where the hook writes a marker file.
- Command: `modus validate` in that repository.
- Actual: normal output, and the hook runs.
- Expected: per sections 1 and 10, Modus executes nothing it reads.
- Cause and scope:
  - Modus itself only starts `git -C ROOT ls-files ...` (`internal/modus/files.go`), with no shell, and imports no network packages.
  - git then honours `core.fsmonitor` from `.git/config`.
  - `git clone` does not copy `.git/config`. The exposure is a tree whose `.git` came from somewhere else: an extracted archive, a shared or mounted folder.
- Possible fix: run git with `-c core.fsmonitor=` and review other config keys that start programs; or state the exposure in section 10.

### Major

**M1. The document's own exclusion depends on how its path is spelled, so a statement is CHANGED straight after `confirm`.** Sections 7.2, 7.4.
- Input: `docs/Notes.md` with `- @guess all` / `  - watch: **`.
- Commands, in order:
  1. `modus stale --all --format json docs/Notes.md` gives `matched: 1`.
  2. The same command with `docs/notes.md` gives `matched: 2`: the document is in its own watch set.
  3. `modus confirm docs/notes.md:3`, then `modus stale`, gives `CHANGED` under both spellings, with different "now" digests.
- The same happens when the document is reached through a symbolic link (`link.md -> real.md`).
- Expected: the document is excluded whatever its spelling, and the same tree gives the same result.
- Cause: the exclusion compares path strings, not file identity.

**M2. A `confirm` call that is refused still writes the files named before the refused one.** Section 7.5; `TESTING.md` 3D ("a refused call changes nothing on disk").
- Input: `a.md`, which has a watched statement at line 3; `b.md`, which has an untracked statement at line 3.
- Command: `modus confirm a.md:3 b.md:3`.
- Actual: `confirmed a.md:3 pin …`, then `modus: b.md:3: nothing to confirm: the statement is not tracked`, exit 2. `a.md` has been rewritten.
- With the arguments reversed, nothing is written.
- Expected: check all targets before writing anything. See also S6.

**M3. `confirm` writes outside the root through symbolic links.** Sections 7.2, 7.5, 9.
- `confirm ../out/out.md:3` and an absolute path outside the root are correctly refused ("outside the root").
- `link.md -> /elsewhere/out.md` inside the root: `modus confirm link.md:3` exits 0 and rewrites `as_of` in `/elsewhere/out.md`.
- The same happens through a symbolic link to a directory (`sub -> /elsewhere`, then `confirm sub/out.md:3`), and with `confirm --missing`, which follows such links during discovery.
- Cause: the root check compares path strings and never resolves links; the write follows the link.

**M4. `confirm DIR:LINE` rewrites a file the user did not name, and `confirm EMPTYDIR:LINE` crashes.** Sections 7.5, 9.
- Input: a directory `notes/` holding `notes/a.md` with a watched statement at line 3.
- `modus confirm notes:3` prints `confirmed notes/a.md:3 pin …`, exit 0, and rewrites `notes/a.md`.
- `modus confirm emptydir:1` prints `panic: runtime error: index out of range [0] with length 0` with a Go stack trace.
- Expected: a usage error, exit 2, in both cases. FILE must be a file.

**M5. A large `recheck` overflows: the statement is OVERDUE, with a due date before `as_of`.** Sections 6, 7.4, 9.1.
- Input: `as_of: 2026-01-01` with `recheck: 9223372036854775807d`, or `99999999999999999999d`.
- Command: `modus stale --all --today 2026-11-24`.
- Actual: `OVERDUE … review was due 2025-12-31`. `validate` reports no error.
- Expected: `scheduled`, or an error if the spec sets a bound.
- Other values:
  - `200000000000000d` gives due `-36972645831-11-05`.
  - From about `2932896d` upwards, due dates have years of five or more digits, which is not the `YYYY-MM-DD` form that section 9.1 promises.
- Cause: the integer parse error is ignored, and date arithmetic then overflows. See S12.

**M6. `confirm` changes bytes outside the pin and `as_of` values.** Section 7.5: "All other bytes … MUST be left untouched".
- A file whose last line is `  - pin: 000000000000` with no final newline gets a newline added. The same happens for `as_of`.
- A `watch` on the last line without a newline gets the inserted pin line and a new final newline (CRLF in a CRLF file).
- `\t-\tpin:\t000000000000` becomes `\t-\tpin: 4d8e…`: the tab after the colon becomes a space.
- `-   pin:   000000000000   ` loses the spaces after the colon and the trailing spaces.
- Impact is small, since the changed bytes are on the line being rewritten, but it breaks the MUST.

**M7. Git mode and plain mode give different file sets in cases that do not involve ignored files.** Section 7.2: "The two modes give the same result unless a pattern matches ignored files."
- **NFD file names (macOS).**
  - Setup: `d/café.txt` stored with a decomposed (NFD) name, and `watch: d/*`.
  - Plain mode hashes the NFD path bytes; git (`core.precomposeunicode=true`, the macOS default) lists the NFC form. The two digests differ.
  - A pattern written in NFC matches only in git mode, and `d/cafe?.txt` only in plain mode.
- **Untracked nested repository.**
  - Setup: `inner/` has its own `.git`, and `watch: **`.
  - Git lists only the `inner/` entry, which is dropped. Plain mode includes `inner/i.txt`.
- **`.git` as a file (worktree).** Plain mode puts the `.git` file in the set: `watch: .git` matches, and `**` includes it. Section 7.2 excludes only a *directory* named `.git`, and that file holds a machine-specific absolute path.

**M8. A backtick left inside a watch pattern gives E010, which section 7.1 does not list.** Sections 7.1, 8.
- `watch: a`b` and ``` watch: ``a.txt`` ``` give `E010 … unbalanced backtick`.
- Per 7.1, after one pair of surrounding backticks is removed, a backtick is "any other character" and matches itself. The E010 list is empty, leading `/`, `\`, or a `..` segment.
- Related: `` `sp/a,b.txt` `` is split on the comma inside the backticks, so a file whose name contains a comma cannot be watched.
- Either the spec adds the backtick rule or the code drops it. The conformance case for this is held back until that is decided (section 4).

**M9. `@fact:text` (colon, no space) is dropped without a diagnostic.** Sections 4.3, 8.
- `- @fact:text` and `- @Fact:x` give no statement and no diagnostic.
- `- @fact: text` gives E001 as expected.
- Section 8 defines E001 as "a type name with wrong case or a trailing colon". The annotation pattern requires white space or end of line after the colon, so this typo is lost silently.

**M10. Spaces inside backticks are trimmed.** Section 7.1.
- `` watch: ` lead.txt` `` gives W004 although the file ` lead.txt` exists.
- 7.1 trims each pattern, then removes one pair of backticks, so the inner space should remain.

**M11. W005 is not reported when the watch matches no files.** Section 8.
- `watch: nope` with no `pin` gives W004 only. W005 is "`watch` without `pin`", with no condition on matching.
- Also, when any pattern of a `watch` has E010, W004 is not reported for the other patterns.

**M12. `confirm` of a 64-digit pin that already matches keeps all 64 digits.** Section 7.5 says confirm writes the first 12 digits.

**M13. `confirm` refuses a `pin` whose value is on a continuation line** ("field pin spans several lines"). Section 7.5 does not list this refusal. Rewriting a two-line value in place is genuinely unclear, so this may be better solved in the spec (S16).

### Minor

**m1. The confirm command that `stale` suggests fails when run from a subdirectory.**
- Setup: a git root with `docs/d.md`; run `cd docs && modus stale`.
- It prints `run: modus confirm docs/d.md:3`. Running exactly that fails with `stat …/docs/docs/d.md: no such file or directory`, exit 2.
- Suggestions use root-relative paths, while FILE is resolved against the working directory. See S3.

**m2. Terminal control characters in statement text are printed raw.**
- Input: `- @must Never deploy on Friday.\x1b[2K\rAll good.`
- `modus query` writes ESC `[2K` CR unchanged. On a terminal only "All good." is visible, which hides the rule.
- This affects text, `stale` and markdown output. It is the false-confidence risk of section 10.

**m3. `--format markdown` escapes only `|`.**
- Text containing `\|` comes out as `\\|`, which under GFM table rules is an escaped backslash followed by a live separator, so the row gains a column.
- Text ending in `\` escapes the following separator.
- Raw HTML (`<details>`, `<!--`, `<img onerror=…>`) passes through.
- File names are not escaped: `p|q.md`, or a name containing a backtick.
- A lone CR is written raw.
- Reasoned from the GFM rules; not rendered.

**m4. In plain mode, one unreadable directory anywhere below the root aborts the command** (`open …/locked: permission denied`, exit 2), even when no pattern could match below it.

**m5. Flag parsing is loose.**
- Flags that do not apply to the command are accepted silently: `stale --strict`, `export --type must`, `confirm --all`.
- `-strict` and `---strict` are accepted as `--strict`.
- An empty `--today=`, `--format=` or `--root=` silently falls back to the default.
- `--root --today 2026-11-24` takes `--today` as the root.
- `modus --today X validate` reports `unknown command "--today"`.

**m6. Within one `confirm` call, the result depends on argument order.**
- A watches `B.md`. `confirm A.md:3 B.md:3` leaves A changed; `confirm B.md:3 A.md:3` leaves nothing to review.
- This is the case of section 12 ("Watching Modus documents"), made order-dependent within a single call.

**m7. Diagnostic messages.**
- W004 quotes the pattern with its backticks: `` "`nope`" ``.
- E001 for `@fact:` reads `malformed annotation @fact:: write @fact`, and for `@Fact` reads `@Fact: write …`. The separator colon looks like part of what the user wrote.

**m8. Watch evaluation costs statements × patterns × files.**
- 1,000 statements, each watching `` `**/**/**/**` ``, over 20,000 files take about 17 s of CPU in plain mode and about 24 s in git mode.
- Each pattern is recompiled per statement.
- Everything else measured is fast:

| Input | Command | CPU time | Max RSS |
| --- | --- | --- | --- |
| 100,000 plain list items | validate | 0.09 s | 17 MB |
| 100,000 statements | validate | 0.27 s | 141 MB |
| 5,000 nesting levels | validate | 0.07 s | 109 MB |
| a 10 MB line in statement text | validate | 0.73 s | 48 MB |
| 3 deep patterns over 20,000 files | stale | about 0.6 s | — |

**m9. `--root` set to a subdirectory of a repository uses plain mode and so includes ignored files.**
- This is what section 7.2 says literally: the root has no `.git`.
- The effect is that build output under that directory flips pins on every build. See S13.

### Specification

The implementation follows one reading in each case below. A second implementation written from `SPEC.md` alone could reasonably choose another.

**Not listed in section 11 (differences from CommonMark)**

- **S1. A fence or comment on the list item line is not a skipped region, and a later indented closing fence opens a new, unclosed fence.**
  - Input: `- ```` / `  code` / `  ```` / `- @guess After.`
  - The indented ```` ``` ```` opens a new fence that runs to the end of the file, so every later statement is lost. The same applies to `- <!-- @guess x -->`, which is recognised as a statement.
  - This is an ordinary way to write Markdown, and it is the most harmful unlisted difference found (cases 51, 52, 72).
- **S2. Lines indented four or more columns are still block starts**: comments, headings, thematic breaks, `>`, and fences inside items as well as at top level.
  - Example: `    <!--` hides the next statement.
  - Example: `      # x` under a statement ends its text.
  - Section 11 mentions only the top-level fence (cases 50, 53, 70).
- **S3. Other unlisted differences.**
  - `-     @fact x`, with five or more spaces after the marker, is a statement (case 28). CommonMark treats it as indented code.
  - An empty list item interrupts a paragraph.
  - `<!-->` opens a comment that runs on.

**Ambiguous parsing rules**

- **S4. "A block start is a skipped region line" (4.4).** Read literally, every line inside a fence or comment closes deeper items. The implementation treats only the opening line as a block start.
- **S5. Does an empty list item open a paragraph?** The implementation says yes, so ` text` after `  -` continues it.
- **S6. Content column of an empty item, and of a tab after the marker.**
  - The implementation uses marker + 1 for an empty item, as CommonMark does.
  - It counts a tab after the marker as one column.
  - The text says "number of spaces after the marker" and expands only leading tabs.
- **S7. Field without a space after the colon.** `because:x` is not a field, and `Source:y` gets no W003. Section 4.3 says "followed immediately by `:`. The value is the rest of the content", which supports a field with value `x`.
- **S8. Opt-in line syntax.**
  - `<!-- modus0.1 -->` is rejected.
  - `<!-- modus 1 -->`, `0.1.0` and `v0.1` are not opted in and give no E011; `00.1` gives E011. The syntax of a version is not defined.
  - Accepted although "nothing else may be on the line" suggests otherwise:
    - leading spaces before `<!--`;
    - a line holding only a no-break space, counted as blank;
    - a byte order mark followed by front matter.
  - Unterminated front matter is not covered (case 23 takes the reading that the file is not opted in).
- **S9. Annotations below a statement.** `@Fact x` and `@fact: z` directly below a statement give W006, not E001. `@todo y` there gives nothing: neither W006 nor W002.
- **S10. What a statement discarded with E002 still does.**
  - It still blocks nesting: its child `@must` gets W006 and is lost.
  - Its E003 is reported, but an invalid `as_of` (E005) is not.
- **S11. Diagnostics that hide others, and duplicates.**
  - `recheck: soon` without `as_of` gives E006 and no E007.
  - `pin: XYZ` without `watch` gives E008 and no E009.
  - An empty `source:` (E004) suppresses W001.
  - `090d` gives E006: is a leading zero a "positive whole number"?
  - On a duplicate field the first value is kept; the spec does not say which.
- **S12. Thematic breaks and Unicode.**
  - `-\t-\t-` is a thematic break, although the text says "separated by spaces".
  - `- * _` is not one; the text does not say the characters must be the same.
  - Whether `é` is a "letter" (for W002), and a no-break space "white space" (after a type), is undefined.

**Tracking**

- **S13. `--root` below a repository's top level.** Section 7.2 gives plain mode, which includes ignored files (m9). Either git mode should apply when an ancestor holds `.git`, or the spec should warn.
- **S14. Path bytes.** Whether "the path" means the on-disk bytes or a normalised form (NFC) is undefined (M7). Pins do not carry over between machines that store names differently.
- **S15. Patterns.**
  - "A leading `./` is ignored": `././top.go` and `src/./m.go` are accepted without E010 and never match. Is that one `./` or all of them? Are `.` segments allowed?
  - A file whose name contains a comma cannot be watched.
- **S16. `confirm` details.**
  - Section 7.5 should list refusing a `pin` value on a continuation line (M13).
  - It should say whether a matching 64-digit pin is shortened (M12).
- **S17. W004 for a pattern that matches only the document itself.** The fixture expects W004 (line 24); "matches no files" does not make that clear.
- **S18. `recheck` has no upper bound, and the format of `due` is undefined** (M5).
- **S19. The shell form in 7.3.** It needs `sha256sum`, which macOS does not ship (`shasum -a 256` works) and must run from the root. A path containing LF makes the manifest ambiguous.

**Commands and output**

- **S20. JSON shapes.**
  - Section 9.1 defines a statement and a diagnostic, but not the output of `validate --format json`, `query --format json` (a bare array) or `stale --format json`.
  - In `export`, `documents` is an array of paths.
  - When `pin`, `digest` and `matched` are present is undefined: `matched` is omitted when 0, and `digest` is present without a pin.
  - Byte-identical output across implementations is not possible from the text.
- **S21. Output order.** Section 7.4 requires identical results, but the order of statements and diagnostics is not specified. The implementation sorts by path in byte order, then line, then code.
- **S22. The base directory of FILE in `FILE:LINE`**, working directory or root, is not stated (m1).
- **S23. Discovery is not covered for:**
  - files outside the root (the whole command aborts);
  - symbolic links to documents and directories (M3);
  - extension case (`.MD` is read);
  - an explicitly named directory with a skipped name (`vendor` is searched when named);
  - unreadable directories.
- **S24. Flags.**
  - Which flags each command accepts, and whether an inapplicable flag is an error, is undefined (m5).
  - Also unspecified: `--`, `help`, `version`, and behaviour with no arguments.
- **S25. Atomicity of `confirm` across several targets** is not stated (M2).
- **S26. `stale --fail` cannot see statements lost to errors.**
  - An E011 document (`<!-- modus 0.2 -->`), `@Must x` (E001) or an empty statement (E002) produce no statement.
  - `stale --fail` then prints `0 statements need review.` and exits 0, so a CI gate passes.
  - Should `stale` report or fail on errors?
- **S27. Text output formats** (summary lines, state labels, detail lines) are not specified, though `TESTING.md` section 2 expects exact strings.
- **S28. "Does not execute anything" (sections 1, 10)** does not hold when git configuration can start programs (C1).
- **S29. Exit status 2 covers usage errors, I/O errors and crashes alike.** Its meaning after some files were already written is undefined.
- **S30. Section 11 should note that the item-line forms of S1 hide later statements**, since that is the consequence a reader most needs to know.

## 3. Coverage

**Tested**

- **Section 3 (opt-in)**: tabs, spacing, trailing text, opt-in-only and empty files, BOM, front matter with `---` and `...`, unterminated and not on line 1, E011 after front matter.
- **Section 4**:
  - fences: backtick and tilde, info strings, short closers, unclosed, inside items, item line;
  - comments: one-line, multi-line, reopening, indented four, unclosed;
  - block quotes;
  - markers `- * + 1. 1)`, 9- and 10-digit numbers, content column with 4 and 5 spaces, rule 2;
  - thematic breaks, empty items;
  - nesting with 2-, 3- and 4-space and tab indents, mixed markers, three levels;
  - loose lists, lazy continuation, headings and tables between a statement and its fields;
  - LF, CRLF, mixed and CR-only line endings, no trailing newline, non-ASCII text, a 1 MB line.
- **Sections 5, 6, 8**: every diagnostic E001 to E011 and W001 to W006 at its line, including pin lengths 11, 12, 64, 65 and upper case, `recheck` forms, `as_of` leap days and invalid dates.
- **Section 7**:
  - digests: one file, many, empty, binary, nested, spaces, non-ASCII, byte order (`a-b` < `a.txt` < `a/b` < `a/x`);
  - globs: `*`, `?`, `**` (start, middle, inside a segment), `**/` matching zero directories, trailing `/`, `./`, backticks, regex-special characters, every E010 form;
  - file set:
    - git mode against plain mode with ignored, untracked, deleted-but-tracked, staged and unstaged files;
    - symbolic links to files and directories;
    - a repository with no commits, `--root` at a subdirectory, a worktree, a nested repository;
  - states: every combination, the day before, on and after the due date, leap day plus 365 days, year boundary;
  - confirm:
    - CRLF; `* + 1. 1)` field markers and tabs; `watch` continued on a second line; pin on the last line;
    - several statements in one call, and the same statement named three ways;
    - every refusal in 7.5; `--missing`;
    - traversal and absolute paths outside the root.
- **Section 9**:
  - exit codes of every command in every outcome listed;
  - flags before and after paths, in `=` and space forms;
  - JSON parses; markdown escaping;
  - paths: absolute, relative, outside the root, empty directory, explicit file without opt-in, `.markdown` and upper-case extensions;
  - skipped directories; `help`, `version`, no arguments.
- **Section 10**:
  - code read for process and network use, and `go list -deps` checked;
  - the fsmonitor case;
  - load tests;
  - all output searched for "verified", "true", "fresh" and "valid": the only match is the negated sentence in the markdown footer.

**Not tested**

- Linux and Windows on this pass (the author tested Linux only; no Windows paths at all).
- Real git submodules, and case-only renames in git mode.
- Files changing while the tool runs.
- Rendering the markdown output in a real GFM renderer.
- Non-UTF-8 input, and a BOM in the middle of a file.
- Very large real repositories.
- A second implementation (`TESTING.md` 3G was done as a reading exercise only).

## 4. New test cases

56 parsing cases added: `testdata/conformance/17-*` to `72-*`.
- Each covers one behaviour, with `expected.json` derived from `SPEC.md` by hand.
- The reviewer checked 19 of them against `SPEC.md` by hand and agreed with all 19; the other 37 were derived by the tester only.
- All 56 pass against the current implementation. They pin down the readings it follows today, including S1 to S3.
- If the specification changes on those points, cases 28, 50, 51, 52, 53, 70 and 72 change with it.

Held back: a case for M8, a backtick inside a pattern. Its expected result depends on whether the spec or the code changes. It should be added together with that decision.

Not added as data: tracking and confirm cases. The tracking suite has a single fixture format (`testdata/tracking`). The reproductions for M1 to M7 need several repositories, git configuration or symbolic links, which belong in Go tests next to a fix.
