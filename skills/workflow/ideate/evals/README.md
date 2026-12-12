# Ideate evals

Benchmark cases for `ideate`, run with the `skill-creator` loop.

## Target

Every eval runs against a fresh `git clone` of `~/Documents/coding/job-hunting/job-scraper`, with
cwd at the clone root. `ideas/` is gitignored, so a clone starts with nothing. Eval 4 copies the
real `ideas/CONTEXT.md`, which holds idea lists and market notes, and one report into the clone
first, so it tests the split into `CONTEXT.md`, `IDEAS.md` and `market/`.

## Cases

| # | Name | Prompt shape | What it checks |
|---|---|---|---|
| 1 | what-next-casual | low-information "what next?" | the whole contract: HTML report, card format, IDEAS.md, scope-only CONTEXT.md, market folder, one subagent, short reply |
| 2 | competitive-gap-hunt | "where do we differentiate?" | market.md depth and sourcing, and ideas citing comparison rows without being cut for a crowded market |
| 3 | focus-arg-alerts | `/ideate alerts` | the focus re-weights but doesn't narrow |
| 4 | rerun-with-context | "what should i build next?" plus a full CONTEXT.md | the split, no questions, no repeats |

## Runner protocol

A subagent can't reach a real user, so each run:

- logs every question it would ask to `outputs/process-log.md`, with the tool, question and
  options, and answers "no strong view";
- logs every subagent it spawned;
- copies the clone's `ideas/` to `outputs/ideas/`, and writes `outputs/final-message.md`.

Question counts, subagent counts and the reply length are graded from the log and the final
message. Everything else is graded from the files.

## Running

```
/skill-creator:skill-creator run evals for ideate
```

## Not covered

Whether the ideas are any good. Open the HTML reports and read them. Triggering accuracy is tuned
separately with skill-creator's description optimiser.
