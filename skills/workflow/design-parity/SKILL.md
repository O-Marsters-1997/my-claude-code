---
name: design-parity
description: >
  Keeps a design prototype and the real app matched with `parity`. Use when the user says
  "sync the prototype", "make the prototype match the app", "does the prototype match", "parity
  check", "which side changed", or after changing the app or the prototype. Covers app to
  prototype (apply `parity check` mismatch lines to the prototype), prototype to app (`parity
  direction`, then design-diff-to-tickets), both sides moved, new pairs (`parity map`), and the
  Open Design agent's rules. Not for designing a new screen (do that in Open Design) or for
  cutting tickets from a design change (use design-diff-to-tickets).
---

# Design parity

`parity` reads `design/manifest.toml` in the app repo, which names the prototype and every pair,
and compares the two sides pair by pair. It measures both in Chromium through Playwright, so
Chromium must be installed on the machine.

## Workflow rule

- Tweaks to existing screens (spacing, type, colour, component states) are made in the app.
- New screens and layout rethinks start in Open Design.

Stating this first stops the prototype and the app drifting in both directions at once.

## App to prototype

Run from the app repo.

1. Edit the app.
2. Run `parity check`. Add `--pair <id>` to narrow it to one pair.
3. Plan the screens and wait for the user's OK before editing the prototype. One approval up front
   beats the user finding half-synced screens.
4. Apply each mismatch line to the prototype's CSS or markup until the check passes.
5. Commit in the prototype repo and run `just prototype-done`.

## Prototype to app

Run `design-diff-to-tickets`. It runs `parity direction` itself.

## Both moved

When `parity direction` reports `both` for a pair, show both file lists and ask which side wins.
Never pick one yourself, because the loser's changes are overwritten.

## Open Design agent

It designs new screens only and never syncs. Before designing, it asks for a `parity check` from
the app repo. It keeps one prototype class per app component, so a later check can match them.

## Prototype bugs and known differences

Fix prototype bugs in the prototype. List a known difference only for something the prototype
can't show, such as data the backend lacks.

## Screenshots

None by default. Run `parity shots` only when the check passes but something still looks wrong.
That means the map is missing an element, so add it to the map rather than fixing the pixels.

## New pairs

Draft them with `parity map --pair <id>`, then review the draft before committing it.
