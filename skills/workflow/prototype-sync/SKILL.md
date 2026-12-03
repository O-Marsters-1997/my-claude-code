---
name: prototype-sync
description: >
  Brings a design prototype back in line with the real app, from static snapshots the app
  captured into the prototype's `snapshots/` folder. Use when the user says "sync the prototype",
  "update the prototype from the snapshots", "make the prototype match the app", "the prototype
  is out of date", or after `just prototype-capture` refreshed the snapshots. Runs inside the
  prototype folder, typically as the Open Design agent on that project. Rebuilds one screen at a
  time to match its snapshot, on the app's own CSS and component markup. Not for designing
  something new (design it in the prototype directly) or for turning a design change into code
  work (use design-diff-to-tickets).
---

# Prototype sync

The app has moved on and the prototype has not. The app captured itself into the prototype's
`snapshots/`:

- `snapshots/<route>.html`: one static page per app route, with the app's CSS inlined.
- `snapshots/components.html`: every shared component and variant on one page. Each `<section>`'s
  `id` is a Storybook story id, its heading is `Component / Variant`, and its `<p>` says when to
  use it.
- `snapshots/components/<story-id>.html`: the same, one story per page.

The snapshots are the source of truth. Where they disagree with an active design system, the
snapshots win. Work from the prototype folder's root; every path below is relative to it.

## 1. Plan, then stop

Read the prototype's entry file and its router before touching anything. Map every
`snapshots/<route>.html` to the prototype screen that renders the same route. Report three lists:

- snapshots with a matching screen,
- snapshots with no screen yet (new screens to add),
- screens with no snapshot (leave them alone and say so).

Stop and wait for the user to confirm the plan.

## 2. Move onto the app's CSS, once

Skip this step if a stylesheet built from the snapshots is already linked.

1. Copy the text of every `<style>` block in `snapshots/components.html` into one stylesheet beside
   the prototype's existing design-system CSS, named after the product (for example
   `design-system/signal.css`). Rewrite font URLs so they resolve from that file to
   `snapshots/assets/fonts/`.
2. Link it from the entry file in place of the prototype's own token, component and base
   stylesheets. Keep any stylesheet a not-yet-rebuilt screen still depends on.
3. Do not delete the old stylesheets yet.

The app's CSS is what makes the rest exact: with the same class names, a screen copied from its
snapshot renders like the app, and later design changes show up as class-level diffs an engineer
can map to components.

## 3. Rebuild one screen at a time

For each mapped route, in the order the user agrees:

1. Rebuild the screen so it renders the snapshot's structure, class names, copy and spacing.
2. Keep it a working prototype: render it from the prototype's mock data and wire its links and
   controls the way the rest of the prototype does. Never paste a snapshot in as a static page.
3. Wherever the snapshot shows a shared component, take its markup from the matching section of
   `snapshots/components.html`, found by the section heading or story id, not from memory.
4. Show the screen at desktop and phone width beside its snapshot, then stop for the user's OK
   before the next screen.

A new screen also gets its entry in the prototype's navigation. A difference you cannot reproduce
from the snapshot alone (an open dialog, a hover state, data the mock lacks) goes in a list for
the user; do not invent it.

## 4. Finish

Once every mapped screen is rebuilt and confirmed:

1. Delete the old stylesheets that nothing links any more, and only those.
2. Tell the user to commit the prototype in its own repo, then run `just prototype-done` in the
   app repo so the app's next design diff does not hand this catch-up back as new work.
3. Report the screens rebuilt, the screens added, the screens left without a snapshot, and the
   differences listed in step 3.
