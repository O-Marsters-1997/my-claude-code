# Dispatch

Per-ticket cost controls (scoped test commands, one batched code-simplifier pass,
/code-review medium, splitting a large ticket) live in /implement. Don't restate them in
dispatch prompts; each subagent runs /implement and gets them from there.

## 1. Select and triage the batch

The batch is every ready ticket for the feature label:

```bash
gh issue list --state open --label "<label>" --label "status:ready" --json number,title,body
```

First, split or sequence any ticket that mixes kinds of work, even when `state.md` exists. One
measured route PR cannot go green while it waits on drift that belongs to no ticket, so:

- **Shared components plus a route.** A ticket that changes a component, token or page shell other
  routes also use, and also a route, is split: file the shared part as its own ticket with
  `file-issue` (same label, `status:ready`), add `- Blocked by #<shared>` to the route ticket and
  move it to `status:backlog`.
- **Wire plus layout.** A ticket that both wires data and changes layout is split the same way;
  the layout ticket is blocked by the wiring one.
- **A ready shared-component ticket and a route ticket whose acceptance check measures that
  component.** The route ticket gets `- Blocked by #<shared>` and goes back to `status:backlog`.

Report each split and each hold. `fleet reconcile` promotes the held tickets once their blocker
closes.

Then, after any split and even when `state.md` exists, run `fleet hotspots "<label>"`. Keep its
output for the report. It prints `none`, or:

- `<path> #<N> #<N> #<N>...`: a hotspot, a path named by three or more ready tickets.
- `stack #<N> #<N>...`: tickets that name the same file, directly or through each other. They are
  stacked in the order printed, first at the bottom (see Stacks). A ticket on no `stack` line runs
  in parallel.

If `<scratchpad>/fleet/state.md` exists and its label matches, reconcile already chose each
ticket's base and worked example. Take those as given (a stacked ticket's base still comes from
its stack) and skip to step 2, keeping only the inline check below. A `state.md` for a different
label is stale; ignore it.

Otherwise, for each ticket, decide: inline, bundle or dispatch. A ticket is **tiny** when it
carries `size:xs`, or is a single-file change with no schema or API change and no new tests
beyond one case.

- **Inline.** The batch's only tiny ticket. Do it in this session. A `tp` worktree, a subagent
  spawn and a skill reload cost more than the ticket.
- **Bundle.** Two or more tiny tickets go to one subagent in one worktree, worked in sequence
  with one commit each, on the bundle branch (see Shared conventions in SKILL.md). One spawn
  and one review instead of one per ticket.
- **Everything else.** Dispatch every ready ticket in parallel off `feat/<slug>`, except stack
  members. Real dependencies live in `## Blocked by`, so a ready ticket is never waiting on
  another: one that needs another ready ticket's code is held and reported as a ticket bug.

A ticket on a `stack` line is never inlined or bundled.

## 1b. Ensure the feature branch

Every PR in this wave targets `feat/<slug>`, or the branch below it in its stack. Create
`feat/<slug>` from `main` if it doesn't exist yet:

```bash
git ls-remote --exit-code --heads origin "feat/<slug>" >/dev/null \
  || { git branch "feat/<slug>" origin/main && git push -u origin "feat/<slug>"; }
```

Use `rtk proxy "git push -u origin feat/<slug>"` where rtk is in play.

## 1c. Record the start time

`fleet land` measures the wave's wall clock from here. Add one line under `Label:` in
`<scratchpad>/fleet/state.md`, creating the file with just the `Label:` line if it doesn't exist,
and replacing any earlier `Started:` line:

```
Started: <date -u +%Y-%m-%dT%H:%M:%SZ>
```

Without it, `fleet land --state <scratchpad>/fleet/state.md` falls back to the earliest wave PR's
creation time.

## 2. One shared exploration pass

Before the first wave, if two or more tickets touch the same ground or follow the same
pattern, explore it once:

- Run `codegraph_explore` once over the symbols and files named in the batch's tickets (the
  "Where to look" lists) when the repo has a `.codegraph/` index, and fold the result into the
  brief. Subagents start from it instead of re-reading the same source.
- Read the completed worked example, the governing ADR or design doc, and CONTEXT.md.
- Write a short brief (files, pattern, gotchas, test command) to
  `<scratchpad>/fleet/brief.md`.
- Write the worked example's `git show --stat <merge sha>` output and its route registration
  into the brief once. Prompts only point at the brief.
- Resolve every doc, prototype and example path to an absolute path when writing the brief.
- Pass the brief's path into every dispatch prompt. Don't let each subagent rediscover it.

When research is needed, spawn the `Explore` agent with `model: "haiku"`. Never let a
lookup default to general-purpose; it costs as much as the implementation.

## 3. Create the worktrees

All worktree work goes through `tp` (see the treepad skill), never `git worktree`. `tp new`
also syncs the local configs a bare worktree lacks.

**Merge setup.** Once per wave, from the repo root. Both settings are shared by every worktree of
the repo, the primary checkout included:

```bash
git config rerere.enabled true
if command -v mergiraf >/dev/null; then
  git config merge.mergiraf.name mergiraf
  git config merge.mergiraf.driver 'mergiraf merge --git %O %A %B -s %S -x %X -y %Y -p %P -l %L'
  attrs="$(git rev-parse --git-common-dir)/info/attributes"
  mkdir -p "$(dirname "$attrs")"
  grep -qs 'merge=mergiraf' "$attrs" || mergiraf languages --gitattributes >>"$attrs"
else
  echo "mergiraf missing"
fi
```

`mergiraf missing` does not stop dispatch. Say so in the report, with
https://mergiraf.org/installation.html.

**Name.** The ticket branch, `issue-<N>/<short-title>`, or the bundle branch for a bundle (see
Shared conventions in SKILL.md).

**Create.** One per dispatched ticket, capturing the path (`tp new` cannot cd for you). Fetch first
so the base is never stale and the subagent has no reason to reset its branch. Create every
unstacked worktree, and the bottom of each stack, up front from `origin/feat/<slug>`:

```bash
git fetch origin
BRANCH="issue-<N>/<short-title>"
tp new "$BRANCH" --base "origin/feat/<slug>"
WT=$(tp status --json | jq -r --arg b "$BRANCH" '.[] | select(.branch == $b) | .path')
[ -n "$WT" ] || { echo "no worktree path for $BRANCH" >&2; exit 1; }
```

An empty `$WT` stops dispatch: spawn no subagent for that ticket.

Use `tp exec <branch> -- <cmd>`
or `tp status --json` to reach an existing worktree, not `cd` or `git -C` on a guessed path.

**Scratch dir.** Create one per dispatched ticket (`mkdir -p <scratchpad>/fleet/<N>`). The
prompt passes its absolute path.

## Stacks

Stacks run beside each other and beside the unstacked tickets. Within a stack, one ticket runs at a
time. Each ticket above the bottom starts only after the one below returned `done` with
`reviewed=yes` (and, with `ci = "async"`, its checks are green):

1. Squash the branch below to one commit, so a later rebase replays one commit. `<its base>` is
   what its PR targets. The lease names the commit the subagent left, so a push by anyone else
   since then is rejected:

   ```bash
   git fetch origin
   tp exec <below> -- sh -c 'old=$(git rev-parse HEAD) && git reset -q --soft "$(git merge-base HEAD origin/<its base>)" && { gh issue view <N below> --json title --jq .title && printf "\nCloses #<N below>\n"; } | git commit -q -F - && git push --force-with-lease="<below>:$old" origin <below>'
   ```

   If it fails after the reset, undo it with `tp exec <below> -- git reset --soft ORIG_HEAD`,
   which keeps every commit and edit. A rejected lease means the branch on origin is not at that
   commit: find out why before retrying.

2. `git fetch origin`, then create the next worktree with `--base "origin/<below>"`. Its prompt has
   `Base: <below>`, so its PR targets the branch below.

A blocked ticket holds every ticket above it: leave them `ready` and report them as held.

When a stack's last ticket returns, squash it the same way and link the stack on GitHub, bottom
first (skip a stack that ended with one PR):

```bash
gh stack link --base "feat/<slug>" <bottom branch> ... <top branch>
```

If `gh stack` is not installed, report `gh extension install github/gh-stack` and the branches to
link. The PRs already target each other.

## 4. Write the dispatch prompt

Every prompt has the same shape, so the cached prefix stays identical across the batch.
Fixed text first, ticket-specific text last.

```
Run /implement for issue #<N> in worktree <path>, branch issue-<N>/<short-title>.

Brief: <scratchpad>/fleet/brief.md (use only the absolute paths in it and here)
Worked example: <merged PR of the previous wave, if any>
Files to touch: <exact absolute paths, from the ticket, ADR table or CONTEXT.md>
Base: <feat/<slug>, or the branch below in a stack>
Regen: <the repo's `Fleet` section in CLAUDE.md: generated paths and command, or none>
Size: <xs|s|unsized, from the ticket's size:* label>
Scratch dir: <scratchpad>/fleet/<N>/ (write every flag, log and temp file here, never /tmp)

Done means: the ticket's `Acceptance check:` command, if it names one, exited 0 on the final branch,
the review passes /implement requires for this size run, findings applied, committed
on the branch, draft PR open with `gh pr create --draft --base <Base>` (never `main`), result written.
On a conflict in a Regen path, take either side, run the Regen command and commit; never hand-merge it.
Commit and push your first edit that passes the type check or its test, or at tool call 30 if none
has, as `wip:` even with the acceptance check still red. Open the draft PR then, push after each
step that passes its check, and never stop early to save turns. Take `wip:` off the PR title when
done. If the ticket plainly needs more than one run, return `blocked` with `SPLIT_REQUEST:` before
editing. Write the report with a `blocked` result as soon as the worktree exists.
Skipping a required review pass is not allowed; return `blocked` instead.
Follow /implement's Return contract.
Read with Read and Grep on absolute paths. Don't chain `cd … && cat; grep; …` across a sibling
worktree: the auto-mode classifier has denied such chains as destructive. If a command is denied,
return `blocked` with the denied command verbatim.
Write your full report to <scratchpad>/fleet/<N>.md.
Return exactly one line and nothing else:
<N> done|blocked <PR URL or blocker reason> reviewed=yes|no <scratchpad>/fleet/<N>.md
Example: 142 done https://github.com/o/r/pull/151 reviewed=yes /tmp/…/fleet/142.md
```

- For a bundle, the first line names every issue in order (`Run /implement for issues #142,
  #145, #150 in worktree …`), `<N>` elsewhere is the lowest issue number, and `Size: xs`. The
  return line lists every number comma-separated (`142,145,150 done <PR URL> …`), and the
  ticket labels move together.
- Name exact files when the mapping is written down anywhere. "Explore the area" is for
  the case where it isn't.
- The one-line return is the contract. Read a ticket's report file only when its status
  is `blocked` or its PR needs a look.
- Treat `done` with `reviewed=no` as not done: don't move the ticket to `in-review`; send the
  subagent back to run the missing passes.
- Move the ticket `ready → in-progress` when you spawn its subagent, and `→ in-review` when
  it returns `done`. Reconcile relies on these labels to find the wave.

## 5. After the batch

Spot-check two subagent transcripts: compare `cache_read_input_tokens` with
`cache_creation_input_tokens` in their `usage` fields. A falling read-to-creation ratio
across the batch means the prompts' shared prefix drifted (reordered fields,
per-ticket text too early). Fix the template before the next batch.

Report to the user:

- the PRs as a numbered list in issue order, one PR per line
  (`1. #151 issue-142/stuck-scrape-run`);
- the blocked tickets with their reason, and any held ticket as a ticket bug;
- each stack, bottom first, and `mergiraf missing` if the merge setup printed it;
- each hotspot from `fleet hotspots`, with its ticket numbers and a suggested refactor ticket
  that would split the shared file (omit the section when there was none).

Once every PR is open, run `fleet land "<label>" --check`. It reads CI and simulates merging the
PRs in order, drafts included, without spawning anything or pushing, and prints one word. End the
report by telling the user to review each PR, then:

- `land`: a PR conflicts now or after an earlier PR merges, or CI is red. Recommend
  `/fleet land <label>` before they merge anything, so every PR can merge in order without
  conflicts. Land never merges; the user merges the PRs themselves, with the method land names.
- `reconcile`: nothing needs preparing. Recommend merging the PRs in order, then
  `/fleet reconcile <label>`. A stack is marked ready and squash-merged with
  `gh stack merge <top PR> --squash` (`--merge` if the repo has squash merges off), which merges
  the whole stack from the bottom up. Land never ran, so there is no merge ancestry to keep. Never
  `gh pr merge` on a stacked PR: it merges into the branch below. After a partial merge GitHub
  documents that it rebases the rest of the stack. If it does not, `/fleet land <label>` is the
  fallback.

A non-zero exit is an error (for example `feat/<slug>` missing, or tickets whose PRs target
another base): show its stderr and stop.

## 6. CI follow-up

Read the top-level `ci` key from `.claude/fleet.toml` (`pre_push` lives under `[checks]`; `fleet init --dry-run` previews a detected file). With no file or `ci = "off"`, do nothing: never read, watch
or poll CI.

With `ci = "async"`, after a ticket returns `done` with `reviewed=yes`, watch its PR's checks in the background
(`gh pr checks <PR> --watch` with `run_in_background`) without blocking the wave. Green costs
nothing. On the first red run, resume that ticket's subagent once with SendMessage, passing the
`gh run view <run-id> --log-failed` excerpt, and ask for one fix pushed. Don't wait for the
re-run, but keep the background watch on that PR. If the subagent can't be resumed, or a later run on that PR is red again, report the PR and the failing check to the user
and stop.
