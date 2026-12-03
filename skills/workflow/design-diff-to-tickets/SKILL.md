---
name: design-diff-to-tickets
description: >
  Turns a design change into scoped GitHub tickets. Use when the user says "design diff to
  tickets", "the prototype changed", "turn this design change into tickets", "what does the design
  update need", or after the design prototype or `DESIGN.md` changed. Reads the prototype path
  from `DESIGN.md` front matter, the prototype's changes since the design the app last built,
  `design/manifest` and the `just design-shots` report, then cuts one ticket per affected screen
  or component. Not for a feature with no prototype change (use to-tickets), a single ad-hoc fix
  (use file-issue), or making the prototype match the app (use prototype-sync).
---

# Design diff to tickets

A design change is a prototype commit the app has not built yet, often with a `DESIGN.md` change.
Turn it into tickets the implementation can pick up one at a time.

## 1. Locate the prototype

Read `DESIGN.md`'s YAML front matter for the prototype path key. Never assume a directory name or
write one into a ticket as a constant: the path is one line in `DESIGN.md` so that moving the
prototype is a one-line edit. If the front matter has no prototype path, stop and ask.

The prototype is either a folder inside the repo or a gitignored symlink to the prototype's own
git repo. If the path is a symlink that does not resolve, the repo usually has a recipe that makes
it (`just prototype-link`); run it, or stop and ask.

## 2. Gather the evidence

- The design diff:
  - Prototype in its own repo: diff from the commit in `design/prototype-ref` (the design the app
    last built) to the prototype's `HEAD`. Use the repo's recipe when it has one
    (`just prototype-diff`, `just prototype-diff --stat`); otherwise
    `git -C <path> diff <ref> HEAD -- .`. Uncommitted prototype changes are not a design yet: ask
    the user to commit them first.
  - Prototype inside the repo: `git diff <base>...HEAD -- <path>`. Take the base from the user,
    else the PR's base, else `origin/main`.
  - Either way, add `DESIGN.md`'s own diff over the same range.
- `design/manifest`, which maps each prototype screen or component to a catalogue story or an app
  route. Use it to turn a changed prototype file into the code that must change.
- The `just design-shots` report, which shows both sides of each manifest pair at 1440px and 390px.
  If it is missing or older than the diff, run `just design-shots` first. Read the report images,
  not only the file names.
- When the prototype has `snapshots/components.html` (the app's components captured from
  Storybook), match changed markup against its sections, whose ids are story ids, to name the
  component a change touches. Changed markup with no matching section is a new component.

A changed prototype file with no manifest entry is a gap, not a skip: raise it as its own ticket
(add the manifest pair) or ask the user. Changes under the prototype's `snapshots/` are captures of
the app, not design: leave them out.

## 3. Cut the tickets

One ticket per manifest pair whose design shot differs, so each is one reviewable PR. Merge pairs
only when they share a component and cannot be changed apart. Per ticket, via `file-issue`:

- Title naming the outcome (`Match the ticket card to the new prototype`).
- What changed, taken from the diff and the shots, with both screen sizes noted.
- The prototype files and the manifest target (story or route), by path read from the manifest.
- Acceptance: the design-shots pair matches at 1440px and 390px, and the frontend definition of
  done holds.
- `Blocked by` where one ticket changes a shared component another uses.

Token and `DESIGN.md` changes that affect many screens become their own first ticket that the rest
are blocked by. A new component is its own ticket, with a story, that the screens using it are
blocked by.

When the repo records the built design in `design/prototype-ref`, the last ticket, blocked by all
the others, moves the ref to the prototype commit the tickets were cut from (`just prototype-done`
or that commit's SHA), so the next diff starts after this design.

## 4. Report

List the tickets with URLs, the manifest gaps, and any shot that differed for a reason the diff
does not explain.
