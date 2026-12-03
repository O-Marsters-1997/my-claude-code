---
name: prototype-sync
description: >
  Brings a design prototype back in line with the real app, using the static snapshots the app
  wrote into the prototype's `snapshots/` folder. Use when the user says "sync the prototype",
  "update the prototype from the snapshots", "make the prototype match the app", "the prototype
  is out of date", or after `just prototype-capture` refreshed the snapshots. Runs inside the
  prototype folder, usually as the Open Design agent on that project. Rebuilds one screen at a
  time to match its snapshot, using the app's own CSS and component markup. Not for designing
  something new (do that in the prototype directly) or for turning a design change into code
  work (use design-diff-to-tickets).
---

# Prototype sync

The app has changed since the prototype was last updated. To catch the prototype up, the app
wrote static copies of itself into the prototype's `snapshots/` folder:

- `snapshots/<route>.html` holds one page per app route, with the app's CSS inlined.
- `snapshots/components.html` holds every shared component and variant on one page. Each
  `<section>` has a Storybook story id as its `id`, a `Component / Variant` heading, and a `<p>`
  saying when to use it.
- `snapshots/components/<story-id>.html` holds the same stories, one per page.

Treat the snapshots as the source of truth. If an active design system says something different,
follow the snapshots. Every path below is relative to the prototype folder's root.

## 1. Plan, then stop

Read the prototype's entry file and its router before you change anything. Match every
`snapshots/<route>.html` to the prototype screen that renders the same route, and report three
lists:

- snapshots with a matching screen
- snapshots with no screen yet, which become new screens
- screens with no snapshot, which you leave alone

Wait for the user to confirm the plan before going on.

## 2. Switch to the app's CSS, once

Skip this step if the entry file already links a stylesheet built from the snapshots.

1. Copy the contents of every `<style>` block in `snapshots/components.html` into one new
   stylesheet next to the prototype's existing design-system CSS. Name it after the product, for
   example `design-system/signal.css`. Rewrite its font URLs so they point from that file to
   `snapshots/assets/fonts/`.
2. Link the new stylesheet from the entry file in place of the prototype's own token, component
   and base stylesheets. Keep any old stylesheet that a screen you haven't rebuilt yet still uses.
3. Leave the old stylesheet files in place for now.

Once the prototype uses the app's class names, a screen copied from its snapshot renders like the
app. Later design changes then show up as class changes that an engineer can match to components.

## 3. Rebuild one screen at a time

Work through the matched routes in the order the user agreed. For each one:

1. Rebuild the screen with the snapshot's structure, class names, copy and spacing.
2. Keep it working the way the rest of the prototype works. Render it from the prototype's mock
   data and wire up its links and controls. Never paste a snapshot in as a static page.
3. For each shared component on the screen, copy the markup from the matching section of
   `snapshots/components.html`. Find it by heading or story id. Don't write the markup from
   memory.
4. Show the screen at desktop and phone widths next to its snapshot, and wait for the user's OK
   before moving to the next screen.

A new screen also needs an entry in the prototype's navigation. Some differences can't be copied
from a snapshot, such as an open dialog, a hover state, or data the mock doesn't have. List those
for the user and don't make them up.

## 4. Finish

When every matched screen is rebuilt and confirmed:

1. Delete the old stylesheets that nothing links to any more. Leave the rest.
2. Tell the user to commit the prototype in its own repo, then run `just prototype-done` in the
   app repo. Skipping that step means the app's next design diff hands this catch-up work back
   as if it were a new design.
3. Report the screens you rebuilt, the screens you added, the screens left without a snapshot, and
   the differences you listed in step 3.
