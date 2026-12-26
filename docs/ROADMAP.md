# Roadmap

Everything after 0.1 is a proposal. None of it should be built before the experiment in `EXPERIMENT.md` has a result. One exception was decided by the project owner on 2026-11-27 and is recorded in `AGENTS.md`: `query --watching`, because the project is aimed at coding agents first and an agent needs that question answered before it edits a file.

## 0.1: track statements (this repository)

Goal: catch documentation that code changes have made unreliable, in the pull request that causes it.

| Item | State |
| --- | --- |
| Specification (`SPEC.md`) | written |
| Line-based parser, seven types, nine fields | implemented |
| Content digest and `watch` / `pin` tracking | implemented |
| Calendar tracking with `as_of` / `recheck` | implemented |
| Commands `validate`, `query`, `stale`, `confirm`, `export` | implemented |
| `query --watching PATH`: statements that depend on a file | implemented (added after the first test pass) |
| Conformance data in `testdata/` | 16 parsing cases, 1 tracking fixture |
| CI workflow that runs Modus on this repository | runs on GitHub, `.github/workflows/ci.yml` |
| Binaries for macOS, Linux and Windows with install scripts | prepared (`.github/workflows/release.yml`); published when a version tag is pushed |
| Independent test pass (`TESTING.md`) | not done |
| Experiment on a real repository (`EXPERIMENT.md`) | not done |

Success criterion: in pull request review, teams catch stale statements they would otherwise have missed, at a false alarm rate they tolerate.

Not in 0.1, though easy to imagine:

- Posting a pull request comment. The tool prints Markdown (`stale --format markdown`); a CI step can post it.
- Listing which watched file changed. A digest says that something changed, not what. With git available, a later version can add that.
- Counting list items that look like rules but are not annotated. Deferred: the resulting "coverage" number would mislead.

## 0.2: compile context for agents (proposal)

Idea from the product review: authors will only keep annotations up to date if they get something back at once. The proposed reward is that their coding agents work from better context.

- `modus context PATH`: for a directory, print the rules (`@must`, `@never`), decisions and statements that need review, as Markdown or JSON, deterministically.
- A local MCP server that exposes the same query, so an agent can ask instead of reading every document.
- Statements in state `changed`, `overdue` or `indeterminate` are handed over with an explicit warning to check the code before relying on them.

Open before building it:

- The claimed benefit (fewer tokens, fewer mistakes) is unmeasured. It needs a comparison against an agent that simply reads the Markdown.
- Scope rules: which documents apply to which directory. `AGENTS.md` already has a nearest-file convention; Modus should reuse it, not invent one.
- A consumer must not treat compiled rules as trusted merely because Modus printed them. See the trust profile below.

## 1.0: audit (speculative)

Structured export for security and architecture teams: what is asserted, on what basis, and what is overdue for review. Listed for completeness. There is no evidence yet that anyone needs it.

## Optional: trust profile

Not part of the core format. For teams that sign commits:

- The owner of a statement is the verified signer of the commit that last touched its line. `by` stays a claim; this is the check.
- A small policy file states who may write which types and who may confirm, for example `must, never: security-team`.
- `modus query --verified` returns only statements that satisfy the policy. An agent loader gives only those to the model as instructions.

Consequences: an agent with its own key can add `@fact` and `@guess` and cannot add rules; a file from outside the repository has no authority by default.

Known limits: a signature proves who, not whether the statement is right; a formatting commit moves ownership of a line; squash merges are signed by the platform, so this needs branch protection as well; it works only inside git.

## Excluded on purpose

| Not doing | Why |
| --- | --- |
| A new file format or extension | Adoption cost. Plain Markdown must keep working without the tool. |
| An own signature format | Git commit signatures and existing attestation formats already do this. |
| Authority, permissions, approval gates, execution | These belong to the agent runtime or a policy engine. Modus outputs data. |
| Numeric confidence scores | Unmeasured numbers create false precision. `fact`, `guess`, `unknown`, plus `source` and `watch`, are enough. |
| Running the `check` field | The tool must stay safe to run on untrusted repositories. |
| Custom types or namespaces | Seven fixed words keep queries comparable across documents. Revisit only with evidence; an `x-` prefix is the likely route. |
| Statement identifiers, imports, inheritance, expressions | Each one turns a convention into a language. |

## Decisions still open

See `SPEC.md` section 12 and `AGENTS.md`.
