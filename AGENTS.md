<!-- modus 0.1 -->

# Modus: notes for contributors and agents

This file is written in Modus, the format this repository implements. Read it as ordinary Markdown. Run `modus stale AGENTS.md` to see which statements below need review after a code change.

If you are here to test the project, start with `docs/TESTING.md`.

## What this project is

- @fact Modus is a Markdown convention plus a command line tool that reports statements for review when the files they watch change.
  - source: SPEC.md section 1
- @fact The reference implementation uses only the Go standard library.
  - source: go.mod
  - watch: `go.mod`
  - pin: a616f62cf849
  - check: Run `go list -m all`; it must list only the module itself.
- @fact Statement recognition is line based and lives in one file.
  - source: SPEC.md section 4
  - watch: `internal/modus/scan.go`
  - pin: c64a7688830d
  - check: Run `go test ./internal/modus -run TestConformanceParsing`.
- @fact The content digest is SHA-256 over a manifest of per-file SHA-256 hashes.
  - source: SPEC.md section 7.3
  - watch: `internal/modus/track.go`
  - pin: 1b3680a5a566
  - check: Run `go test ./internal/modus -run TestDigestMatchesIndependentComputation`.
- @fact The only external program the tool runs is `git ls-files`.
  - source: internal/modus/files.go
  - watch: `internal/**/*.go`, `cmd/**/*.go`
  - pin: b0539241fc33
  - check: Search the Go sources for `exec.Command`.

## Rules

- @must Run `go vet ./...` and `go test ./...` before calling a change done.
- @must Change `SPEC.md`, `testdata/` and the code together when behaviour changes.
- @must Derive expected test results from `SPEC.md` by hand.
  - because: Expected results produced by the implementation only prove that it agrees with itself.
- @must Report the need for review in tool output, and nothing stronger.
  - because: SPEC.md section 10: the tool cannot know whether a statement is true.
- @never Execute, evaluate or fetch anything named in a document. `check`, `source` and `until` are text.
- @never Label a statement "verified", "true" or "fresh" in any output.
- @never Add a command that confirms every changed statement at once.
  - because: Confirmation must stay a deliberate act per statement.
- @never Add a dependency outside the standard library without discussing it first.
- @want Keep the number of types and fields from growing.
- @want Keep every new feature usable without a language model.

## Decisions

- @decided Statements are tracked by a content digest (`pin`), not by a commit id.
  - because: A digest survives rebase, squash merge and shallow clones, and works without git.
  - until: The other design group argues for `revision` with a case the digest cannot handle.
- @decided Recognition rules are defined on lines, not on a CommonMark syntax tree.
  - because: The rules can be reimplemented in any language, and the tool needs no Markdown library.
  - until: A difference listed in SPEC.md section 11 causes a real document to be misread.
- @decided Annotations use `@type` at the start of a list item.
  - by: the project owner
  - because: Visible, easy to search, and never matched by accident.
- @decided Authority and signatures stay outside the format.
  - because: A document cannot grant itself authority; git already signs commits.

- @decided `query --watching` is built before the experiment has a result.
  - by: the project owner, 2026-11-27
  - because: The project is aimed at coding agents first. An agent must be able to ask which statements depend on a file before it changes that file.
  - until: The experiment in docs/EXPERIMENT.md fails; then the feature goes with the project.

## Not known yet

- @unknown Whether `watch` catches stale statements in a real repository at a useful precision and recall.
  - check: Run the protocol in docs/EXPERIMENT.md.
- @unknown Whether two people assign the same type to the same sentence.
- @unknown The final name of the project. "Modus" collides with existing projects.
- @guess Annotating and maintaining `watch` paths costs less than the stale documentation it catches.
- @guess Digest mismatches caused by line-ending conversion will be rare in practice.

## Handoff

Version 0.1 of the specification and the tool is written and passes its own tests. It has not been tested by anyone else, and the experiment has not been run. Next: an independent test pass (`docs/TESTING.md`), then the experiment (`docs/EXPERIMENT.md`).
