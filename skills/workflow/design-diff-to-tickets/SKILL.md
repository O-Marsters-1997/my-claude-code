---
name: design-diff-to-tickets
description: >
  Turns a design change into scoped GitHub tickets. Use when the user says "design diff to
  tickets", "the prototype changed", "turn this design change into tickets", "what does the design
  update need", or after the design prototype or `DESIGN.md` changed. Reads the prototype path
  from `DESIGN.md` front matter, the prototype's changes since the app last built a design,
  `design/manifest` and the `just design-shots` report, then cuts one ticket per affected screen
  or component. Not for a feature with no prototype change (use to-tickets), a single ad-hoc fix
  (use file-issue), or making the prototype match the app (use design-parity).
---

# Design diff to tickets

A design change is a prototype commit the app hasn't built yet, often with a `DESIGN.md` change
alongside it. Turn it into tickets the implementation can pick up one at a time.

## 1. Find the prototype

Read the prototype path from `DESIGN.md`'s YAML front matter. Never assume a directory name, and
never write the path into a ticket as a fixed value. Keeping it on one line of `DESIGN.md` means
moving the prototype only takes a one-line edit. If the front matter has no prototype path, stop
and ask.

The path is either a folder inside the repo or a gitignored symlink to the prototype's own git
repo. If it's a symlink that doesn't resolve, run the repo's recipe for making it (usually
`just prototype-link`). If there isn't one, stop and ask.

## 2. Gather the evidence

- `parity direction`, which says per pair whether the app, the prototype or both moved. Ticket
  only the pairs where the prototype moved. For `both`, ask the user which side wins before
  cutting anything.
- The design diff. Which command you use depends on where the prototype lives.
  - If it's in its own repo, diff from the commit in `design/prototype-ref` to the prototype's
    `HEAD`. That ref is the last design the app built. Use the repo's recipe if it has one
    (`just prototype-diff`, or `just prototype-diff --stat` for a summary), otherwise run
    `git -C <path> diff <ref> HEAD -- .`. If the prototype has uncommitted changes, ask the user
    to commit them first, because the diff can't see them.
  - If it's inside the repo, run `git diff <base>...HEAD -- <path>`. Use the base the user gives,
    else the PR's base, else `origin/main`.
  - Either way, also diff `DESIGN.md` over the same range.
- `design/manifest`, which maps each prototype screen or component to a catalogue story or an app
  route. Use it to work out which code a changed prototype file affects.
- The `just design-shots` report, which shows both sides of each manifest pair at 1440px and 390px.
  If the report is missing or older than the diff, run `just design-shots` first. Look at the
  images in the report, not just the file names.
- `snapshots/components.html`, if the prototype has one. It holds the app's components captured
  from Storybook, and each section's id is a story id. Match changed markup against these sections
  to name the component a change touches. Changed markup that matches no section is a new
  component.

A changed prototype file with no manifest entry still needs handling. Either raise a ticket to add
the manifest pair, or ask the user. Ignore changes under the prototype's `snapshots/`, because
they're copies of the app and not design.

## 3. Cut the tickets

Make one ticket per manifest pair whose design shot differs, so each ticket is one reviewable PR.
Only merge pairs that share a component and can't be changed separately. Write each ticket with
`file-issue`, including:

- a title that names the outcome (`Match the ticket card to the new prototype`)
- what changed, taken from the diff and the shots, noting both screen sizes
- the prototype files and the manifest target (story or route), with paths read from the manifest
- acceptance criteria: the frontend definition of done holds, plus these two lines for the pair:
  - `parity check --pair <id>` passes.
  - Mismatch lines at ticket time: <pasted `parity check --pair <id>` output>
- `Blocked by` wherever one ticket changes a shared component another ticket uses

Token and `DESIGN.md` changes that affect many screens get their own ticket first, and the rest
are blocked by it. A new component also gets its own ticket, including a story, and the screens
that use it are blocked by it.

If the repo records the built design in `design/prototype-ref`, add a last ticket blocked by all
the others. It moves the ref to the prototype commit you cut the tickets from, with
`just prototype-done` or that commit's SHA, so the next diff starts after this design.

## 4. Report

List the tickets with their URLs, the manifest gaps, and any shot that differs for a reason the
diff doesn't explain.
