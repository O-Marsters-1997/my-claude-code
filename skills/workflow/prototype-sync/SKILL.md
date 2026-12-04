---
name: prototype-sync
description: >
  Brings a design prototype back in line with the real app, using the static snapshots the app
  wrote into the prototype's `snapshots/` folder. Use when the user says "sync the prototype",
  "update the prototype from the snapshots", "make the prototype match the app", "the prototype
  is out of date", or after `just prototype-capture` refreshed the snapshots. Runs inside the
  prototype folder, usually as the Open Design agent on that project. Stops once for the plan and
  once to review the first rebuilt screen, then rebuilds every remaining screen in one pass with
  the app's own CSS and component markup. Not for designing something new (do that in the
  prototype directly) or for turning a design change into code work (use design-diff-to-tickets).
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

A sync stops for the user twice: to approve the plan, and to review the first rebuilt screen.
After that it runs to the end and reports once. Stopping after every screen made the user think
the sync was finished when only 4 of 11 items were done.

## 1. Plan, then stop

Read the prototype's entry file and its router before you change anything. Match every
`snapshots/<route>.html` to the prototype screen that renders the same route, and list:

- snapshots with a matching screen
- snapshots with no screen yet, which become new screens
- shared pieces with no route of their own, such as toasts, dialogs, a keyboard-shortcuts sheet
  or an activity tray. Find them in `snapshots/components.html` and list each one as its own item.
  Left off the plan, they only turn up at cleanup.
- screens with no snapshot. Ask the user whether to restyle each one in the app's style or leave
  it as it is.

State the total M: every screen and shared piece you will rebuild, counting a screen without a
snapshot only if the user wants it restyled. Give the order you'll work in.
Wait for the user to confirm the plan.

## 2. Set up the app's CSS and routes, once

Skip any part that's already done.

1. Copy `snapshots/assets/fonts/` into `design-system/fonts/`.
2. Copy the contents of every `<style>` block in `snapshots/components.html` into one new
   stylesheet named after the product, for example `design-system/signal.css`. Point its font URLs
   at `design-system/fonts/`. Nothing in the prototype may point into `snapshots/`, because step 4
   deletes it.
3. Link the new stylesheet from the entry file. Move the prototype's old stylesheets into a cascade
   layer, for example `@import url("tokens.css") layer(legacy);`. Unlayered rules beat layered
   ones, so rebuilt screens get the app's styling and screens you haven't reached yet still render.
4. Add the route and nav entry for every new screen now, each showing a placeholder until you build
   it. A nav link that falls through to home mid-sync looks like a bug to the user.

Once the prototype uses the app's class names, a screen copied from its snapshot renders like the
app. Later design changes then show up as class changes that an engineer can match to components.

## 3. Rebuild every screen

For each screen and shared piece:

1. Rebuild it with the snapshot's structure, class names, copy and spacing.
2. Keep it working the way the rest of the prototype works. Render it from the prototype's mock
   data and wire up its links and controls. Never paste a snapshot in as a static page.
3. For each shared component, copy the markup from the matching section of
   `snapshots/components.html`. Find it by heading or story id. Don't write the markup from memory.
4. When the snapshot shows data the mock lacks, render the structure from existing mock entities.
   Add only the mock data the layout needs, and note the gap for the final report.

Some differences can't be copied from a snapshot, such as an open dialog or a hover state. List
those for the user and don't make them up.

**The one review.** Rebuild the first screen and show it at desktop and phone widths next to its
snapshot. The stylesheet switch and this screen settle the house style, so a correction here
carries into every later screen. Open with "1 of M done; the prototype only matches the app once
all M are." Wait for the user's OK.

**The rest, in one pass.** After the OK, build every remaining item without stopping to ask. With
the stylesheet, shell, routing and shared helpers in place, screens that don't depend on each other
can go to separate subagents, one file per screen, each given the rules above. Join their files up
yourself and test them together in one pass. If something blocks you before the end, open your
message with "N of M done; the prototype only matches the app once all M are."

## 4. Finish

The sync is done when nothing old is left:

1. Delete the old stylesheets, the legacy layer, and any old screen code and helpers that nothing
   uses any more. Keep only what a screen the user chose to leave as it is still needs.
2. Check that every other route uses the app's styling. Grep the prototype's markup for class names the
   new stylesheet doesn't define. Each hit is an old class left behind; replace it.
3. Click through every screen at desktop and phone widths. Fix every console error.
4. Delete `snapshots/`. Nothing links to it now, and `just prototype-capture` writes it again for
   the next sync.
5. Tell the user to commit the prototype in its own repo, then run `just prototype-done` in the
   app repo. Skipping that step means the app's next design diff hands this catch-up work back as
   if it were a new design.
6. Report M of M done, the screens you rebuilt and added, what happened to screens without a
   snapshot, each mock-data gap, and the differences you listed in step 3.
