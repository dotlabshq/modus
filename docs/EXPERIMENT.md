# Experiment: does statement-level tracking work?

This experiment decides whether the project continues. It is not done yet.

## Question

When code changes make a documented statement unreliable, does Modus flag that statement, without flagging so many others that people stop reading the report?

## Why this needs care

The easy way to run this produces a flattering result that means nothing: write the `watch` paths while already knowing which files changed later. The protocol below exists to prevent that.

## Protocol

1. **Pick a repository** with real documentation and at least a year of history: an `AGENTS.md`, `ARCHITECTURE.md`, a detailed README or a `docs/` folder. It should be one you did not write.
2. **Pick a start commit** *S* well in the past, with at least 100 merged changes after it.
3. **Annotate at S, blind.** Check out *S*. Convert the documents' claims into Modus statements with `watch` patterns. Whoever does this, a person or an agent, MUST NOT look at any commit after *S*. Run `modus confirm --missing` and commit the result on a side branch. Record how long this took.
4. **Replay.** For each later change *C*, in order: apply *C*'s changes to everything except the annotated documents, run `modus stale --format json`, record which statements are flagged, then run `modus confirm` on the flagged ones so that the next step starts clean.
5. **Label ground truth.** For every statement and every change, a reviewer who has not seen the tool's output decides: did this change make the statement wrong, incomplete or misleading? This is the expensive step and it needs a human. Two reviewers on a sample give an agreement figure.
6. **Baselines**, computed on the same replay:
   - *Document level*: flag the whole document when any file watched by any of its statements changes.
   - *Calendar only*: every statement gets `recheck: 90d` and no `watch`.

## Measures

| Measure | Definition |
| --- | --- |
| Recall | Of the statement-change pairs labelled stale, the share Modus flagged. |
| Precision | Of the pairs Modus flagged, the share labelled stale. |
| Alerts per change | Mean number of flagged statements per replayed change. |
| Review load against the document baseline | Sentences a reviewer must re-read with statement tracking, divided by the same for document tracking. |
| Annotation cost | Minutes per statement at step 3. |
| Upkeep cost | Number of `confirm` actions over the replay, and how many `watch` patterns had to be corrected. |
| Missed by scope | Stale pairs that no path list could have caught (claims about "all" of something). |

Also record, for the type set: two annotators label the same 50 sentences independently; report how often they choose the same type.

## Reading the result

Decide thresholds before looking at the numbers. Suggested starting points, to be argued over, not adopted blindly:

- Recall below one half means the wedge does not work: most stale statements go unnoticed.
- Precision below one quarter means alert fatigue: three of four flags waste the reader's time.
- If statement tracking does not clearly reduce review load compared with document tracking, the statement-level design has no advantage over existing tools.

If the result is poor, stop. A second experiment (do agents that are given Modus context make fewer mistakes?) only makes sense after this one passes.

## Threats to validity

- One repository is one data point.
- Blind annotation by an agent tests the agent's skill at choosing paths as much as the format.
- Ground truth labelling is subjective at the edges; report agreement.
- A repository chosen because it has good documentation is not typical.
