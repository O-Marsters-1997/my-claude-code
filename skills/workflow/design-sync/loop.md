# loop

`/design-sync loop <pair>` drives one pair to a clean `parity check --pair <id>` through Command
Center, one round at a time. A round is one ticket: this skill files it, the user dispatches it in
Command Center, and the next `/design-sync loop <pair>` measures what came back. When the round
falls short, the cause is fixed in the skills repo before the next round is dispatched, so the
loop improves the agent rather than retrying it.

Run it from the app repo. Conventions (like for like, no evidence no close, labels) are in
[SKILL.md](SKILL.md).

## Route

The open issues are the state. Find the pair's open round with
`gh issue list --label parity-loop --state open --search "in:title \"Parity loop: <pair>\""`.

| Open round | Step |
| --- | --- |
| none | [Start](#start) |
| `status:backlog`, blocked by a skills-repo issue | [Unblock](#unblock) |
| anything else | [Reconcile](#reconcile) |

More than one open round for a pair is a bug: list them and ask which to keep.

## Start

1. Find the feature: the open to-app parent's `project:design-*` label and its branch
   (`feat/design-<date>`). Without an open to-app parent, stop and point at `/design-sync to-app`.
2. Measure the feature branch, not your checkout: in a worktree of that branch, pulled, run
   `just web-dev` and then `parity check --pair <id> --summary`. Keep the exit code and output.
   Exit 0 means the pair passes: say so and stop.
3. A `data-mismatch` makes every other line noise. The round's ticket then fixes the fixture only
   (see Like for like in SKILL.md).
4. File the round with `file-issue`, title `Parity loop: <pair> round <n>`, where `n` is one more
   than the pair's highest closed round. Labels: the feature label, `prototype:<name>`,
   `parity-loop` and `status:ready` (create `parity-loop` if missing). The body holds:
   - the `--summary` output and the commit it was measured at
   - for a later round, the last round's verdict and diagnosis, and the skills-repo issue whose fix
     it waited on
   - where to look: the manifest targets for the elements with the most lines, shared components
     first, then layout, then missing elements
   - the acceptance criteria apply-app gives a pair ticket, ending with the line
     ``Acceptance check: `parity check --pair <id>` ``
5. Report the URL, then tell the user to dispatch it in Command Center and to run
   `/design-sync loop <pair>` once its PR is merged or its run has stopped.

## Reconcile

1. Find the round's PR: `gh pr list --state all --search "<issue number>"`. Note whether it merged,
   and read the `Acceptance check:` line and any `blocked` report in its body. No PR and a run that
   has not stopped means it is still going: say so and stop.
2. Close the round. Merged: close the issue as completed. Otherwise: close it as not planned and
   leave the PR alone; merging it stays the user's call. Comment the PR link either way. The next
   round is always a fresh issue, so a closed round keeps its own verdict.
3. Measure as Start step 2 does, on the feature branch when the PR merged and on the PR's head
   otherwise.
4. Give the verdict against the round's starting counts:
   - **pass**: exit 0. The loop for this pair is over. Report it and stop.
   - **progress**: fewer mismatch, missing and unmapped lines, but not exit 0.
   - **stalled**: about the same counts.
   - **regressed**: more lines, or a pair that passed before now fails.
   - **unmeasured**: the PR claims a result that your run does not reproduce. Treat it as the worst
     of the above, because a claim that does not reproduce is the failure this loop exists to catch.
5. For anything short of pass, diagnose why the agent stopped where it did before proposing
   anything. Read the PR body, the diff and the agent's transcript (the session in Command Center,
   or its `.jsonl` under `~/.claude/projects/`), and put the cause in one of these:
   - **skill**: an instruction in the skills repo led it wrong or left it without a step: it did
     not run the check, ran it somewhere else, read lines in the wrong order, hit the turn limit
     on a ticket shaped like this one, or a hook blocked it.
   - **parity**: the tool measured wrong: a line that is not a real difference, or a real one it
     missed. Show the line and both rendered values.
   - **manifest or fixture**: `design/manifest.toml` or the pair's fixture maps the wrong thing.
   - **scope**: the instructions were right and the run made honest progress, but the gap is more
     than one run can close.
   Quote the transcript or the line that shows it. Name the exact file and passage to change.
6. Report the verdict, the counts before and after, the diagnosis and the proposed fix, then ask
   the user to confirm the fix. Stop until they answer.

### On confirmation

- **skill** or **parity**: file the fix in the skills repo with `file-issue`
  (`gh issue create --repo <skills repo>`), naming the file, the passage and the evidence. Then
  start the next round as in Start, but label it `status:backlog` instead of `status:ready` and
  add `Blocked by <skills repo>#<n>` to its body, because a round dispatched before the fix lands
  repeats this one. Tell the user to dispatch it once that issue's PR merges, and to run
  `/design-sync loop <pair>` to release it.
- **manifest or fixture**: the fix is in the app repo, so the next round's ticket does it first.
  Start the next round as `status:ready`.
- **scope**: start the next round as `status:ready`, scoped to what is left.

## Unblock

Read the skills-repo issue the open round is blocked by. When it is closed by a merged PR, make
the fix live where Command Center's agents run: pull the skills repo's main (its post-merge hook
runs `setup.sh`, which rebuilds `parity`), then `npx skills update`. Then re-measure as Start step 2 does, put the fresh `--summary` output in the round's body, move it
to `status:ready`, and tell the user to dispatch it in Command Center. Otherwise report what it
still waits on and stop.
