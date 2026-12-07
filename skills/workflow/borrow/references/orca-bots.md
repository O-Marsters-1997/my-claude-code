# Worked example: Orca's bots

Stages 1 and 2, run by hand on `stablyai/orca`.

## Locate

- Repo: about 42.7k files, 527 MB, mostly TypeScript. A full clone and index were never needed.
- Counting `bot` matches per folder in the file list put the feature in three places:
  `src/main/bots` (about 440 source files, the core), `src/shared/bots` (types shared across
  processes) and `src/renderer/src/components/bots` (UI, left out).
- User docs: `docs/site/content/docs/bots/*.mdx`, read first for what bots do.

## Understand

- Sparse checkout of the core without tests: 319 files.
- `codegraph init -y .` took 5 s and peaked at 1.25 GB. It still walked git's list of 40k paths,
  skipping the missing ones, which is why memory does not shrink with the slice. Indexing the whole
  repo, tried earlier, exhausted memory and forced a hard restart.
- Natural-language `codegraph explore` came back scattered. `grep '^export'` on the spine files,
  then `codegraph node <name>` per export, worked.

## The brief's three sentences

A bot is an identity kept as files (purpose, memory, skills), rebuilt into a preamble each turn on
top of a stateless agent. Requests from chat, schedules or relayed events are checked against a
"who can ask" list and queued as turns, and anything that needs a human becomes a tracked item
parked as needs-you or waiting. Code changes always go to separate workers in isolated worktrees,
whose PRs and completion events wake the bot again.

Invariants it surfaced, the kind stage 3 checks against ADRs:

- The agent holds no state between turns; identity lives in files.
- Every request passes the "who can ask" check before it becomes a turn.
- Code changes never happen in the bot's own checkout.
