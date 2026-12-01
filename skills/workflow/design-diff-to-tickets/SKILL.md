---
name: design-diff-to-tickets
description: >
  Turns a design change into scoped GitHub tickets. Use when the user says "design diff to
  tickets", "the prototype changed", "turn this design change into tickets", "what does the design
  update need", or after a PR that touches the design prototype and `DESIGN.md`. Reads the
  prototype path from `DESIGN.md` front matter, the git diff under that path, `design/manifest`
  and the `just design-shots` report, then cuts one ticket per affected screen or component. Not
  for a feature with no prototype change (use to-tickets) or a single ad-hoc fix (use file-issue).
---

# Design diff to tickets

A design change is a PR that touches the prototype and `DESIGN.md`. Turn it into tickets the
implementation can pick up one at a time.

## 1. Locate the prototype

Read `DESIGN.md`'s YAML front matter for the prototype path key. Never assume a directory name or
write one into a ticket as a constant: the path is one line in `DESIGN.md` so that moving the
prototype is a one-line edit. If the front matter has no prototype path, stop and ask.

## 2. Gather the evidence

- The diff under the prototype path and `DESIGN.md`: `git diff <base>...HEAD -- <path> DESIGN.md`.
  Take the base from the user, else the PR's base, else `origin/main`.
- `design/manifest`, which maps each prototype screen or component to a catalogue story or an app
  route. Use it to turn a changed prototype file into the code that must change.
- The `just design-shots` report, which shows both sides of each manifest pair at 1440px and 390px.
  If it is missing or older than the diff, run `just design-shots` first. Read the report images,
  not only the file names.

A changed prototype file with no manifest entry is a gap, not a skip: raise it as its own ticket
(add the manifest pair) or ask the user.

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
are blocked by.

## 4. Report

List the tickets with URLs, the manifest gaps, and any shot that differed for a reason the diff
does not explain.
