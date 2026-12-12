---
name: design-sync
description: >
  Keeps a design prototype and the real app matched, in either direction, with `parity`. Use when
  the user says "design sync", "sync the prototype", "make the prototype match the app", "does the
  prototype match", "parity check", "which side changed", "design diff to tickets", "the prototype
  changed", "turn this design change into tickets", "what does the design update need", or after
  changing the app, the prototype or `DESIGN.md`. Subcommands are `/design-sync to-prototype`,
  `/design-sync to-app`, `/design-sync apply`, and a bare `/design-sync` that reports status and
  recommends a direction. Not for designing a new screen (do that in Open Design), a feature with
  no prototype change (use to-tickets) or a single ad-hoc fix (use file-issue).
---

# Design sync

`parity` reads `design/manifest.toml` in the app repo, which names the prototype and every pair,
and compares the two sides pair by pair. It measures both in Chromium through Playwright, so
Chromium must be installed on the machine.

Sync is issue-driven. A run files one GitHub issue describing the work for one direction, and the
side that receives it applies it.

## Router

| Command | Where | What it does |
| --- | --- | --- |
| `/design-sync` | either | Status, then a recommended direction |
| `/design-sync to-prototype` | app repo | Files or supersedes the issue that brings the prototype in line with the app |
| `/design-sync to-app` | either | Files or supersedes the issue that brings the app in line with the prototype |
| `/design-sync apply` | receiving side | Applies the open issue for the folder it runs in |

The direction files hold the steps. Read the one you need and follow it.

- `to-prototype`: `to-prototype.md`
- `to-app`: `to-app.md`
- `apply` in the prototype folder: `apply-prototype.md`
- `apply` in the app repo: `apply-app.md`

`apply` works out which issue to take from the folder it runs in. A folder holding
`design-sync.toml` is the prototype; an app repo holding `design/manifest.toml` is the app.

## Status

A bare `/design-sync` changes nothing.

1. Run `parity direction` from the app repo. It reports, per pair, a status: `app-behind` (only
   prototype files changed), `prototype-behind` (only app files changed), `both` or `in-sync`.
2. List the open sync issues each way, filtered by the `prototype:<name>` label (see Setup):
   `gh issue list --label prototype:<name> --state open`. The direction files fix how an issue's
   title names its direction.
3. Recommend one direction from the two results. `prototype-behind` pairs point to
   `to-prototype`. `app-behind` pairs point to `to-app`. For `both`, show
   both file lists and recommend `to-app`, because to-app wins (see Conventions).

## Conventions

- **One open issue per direction.** A new run closes the old open issue as superseded and links
  the new one.
- **`design/prototype-ref`** (app repo) moves only when to-app work is built.
- **`app_ref`** in the prototype's `design-sync.toml` moves only when to-prototype work is applied.
- **Sync commits** carry a `Design-Sync: app@<sha>` trailer and contain nothing else.
- **To-app wins.** A to-prototype run defers any pair named in an open to-app issue, because
  applying it would overwrite the prototype changes the app has yet to build.
- **No evidence, no close.** A sync PR closes its ticket only when its body pastes the passing
  `parity check --pair <id> --summary` output. A PR that says the check or the shots were not run
  stays draft, and its ticket stays open. That clean check is a route PR's definition of done.

## Like for like

`parity check` exits 0 only when nothing unexplained is left: no mismatch, missing element,
unserved URL, unmapped required class or data mismatch. A `[[pair.known]]` entry, with its reason,
is the only way to explain a difference. Never add a tolerance to quieten noise. Each line starts
with its pair id. `--summary` prints each pair's counts by element and by property instead of
every line.

To read a round's result, not just its counts, save the run before the change with
`parity check --pair <id> --write-baseline <file>`, then run `parity check --pair <id> --baseline <file>`
after it. Each pair gets a verdict (`pass`, `progress`, `stalled` or `regressed`) with its line
totals before and after. A `missing` line that now reports as a mismatch is counted as converted,
not as a regression. The verdict changes the exit code only with `--fail-on-regression`, which
exits 1 for a regressed pair, a data mismatch or a failing pair the baseline lacks. That flag gates
CI on an app with known mismatches, so it fails only when the app gets worse. It never closes a
ticket: a sync PR is done only when `check` passes without it.

A baseline line for a style property (not `top`, `left`, `width` or `height`) carries the app's value,
so a style mismatch whose app value changes judges `regressed`. A baseline written before this has
valueless lines that match any value: rewrite it with `--write-baseline` to record values.

Both sides must show the same thing, or every line is noise:

- **Same data.** A pair's `fixture` command must serve the prototype's own view models, built from
  its `data/*.js` (`window.VIEW.<page>`), not a capture of the app's demo. When the two pages share
  under half their words, `check` prints `data-mismatch` first and fails. Fix the fixture before
  reading any other line.
- **Same element.** Each selector measures the first rendered match on its side. A selector with no
  rendered match reports `missing`.
- **Same state.** Overlays and interactive states get a `[[pair.state]]` with steps on both sides:
  the command palette, key sheet, menus, dialogs, a collapsed rail, the composer. The default state
  never shows them, so without a state they are never measured.

```toml
[[pair.state]]
name = "palette"
app.steps = [{ kind = "click", selector = '[data-component="palette-trigger"]' }]
prototype.steps = [{ kind = "click", selector = ".palette-trigger" }]
```

Step kinds are `click`, `hover` and `localStorage` (`key`, `value`, then a reload). A `query`
on either side is appended to its URL instead.

## Workflow rule

- Tweaks to existing screens (spacing, type, colour, component states) are made in the app.
- New screens and layout rethinks start in Open Design.

Following it stops the prototype and the app drifting in both directions at once.

## Prototype bugs and known differences

Fix prototype bugs in the prototype. List a known difference only for something the prototype
can't show, such as data the backend lacks.

## Screenshots

None by default. Run `parity shots` only when the check passes but something still looks wrong.
That means `design/manifest.toml` is missing an element, so add it there rather than fixing the pixels.

## New pairs

Draft them with `parity map --pair <id>`, then review the draft before committing it.

## Required classes

An unmapped prototype class only warns, so a route can rebuild a shared component inline and still
pass. Add a shared class (`.btn`, `.chip`) to `required = [...]` under `[parity]` in
`design/manifest.toml` once the app has a component for it. From then on `parity check` fails
whenever a prototype page renders that class without a `[[pair.element]]` mapping.

Page layout gets the same check per pair. Every route pair lists its top-level layout blocks
(`.ins-grid`, `.slots`, `.tk-tabs`) in `required = [...]` on its `[[pair]]`. They add to the global list for that
pair only, so shell classes that every page renders stay out of it.

## Setup

One-off, per prototype.

### `design-sync.toml`

Lives at the root of the prototype folder.

```toml
app_repo = "owner/app"
app_path = "../app"
app_ref  = "3f2a9c1"
label    = "prototype:checkout"
```

- `app_repo`: the app's GitHub repo, where `to-app` issues are filed.
- `app_path`: the app checkout, relative to the prototype folder.
- `app_ref`: the app commit the prototype last matched.
- `label`: the issue label that scopes this prototype's sync issues.

### Build the fixture

A pair's `fixture` command prints one JSON object on stdout, keyed by URL, and `parity` serves it
for the app's requests. Both preconditions must hold first:

- **The app loads its views as JSON under `/api/`.** `parity` intercepts only `/api/*`
  (`internal/browser/browser.go` in [parity](https://github.com/O-Marsters-1997/parity)), so a
  page whose data arrives any other way is never served the fixture. If the app renders
  server-side or fetches elsewhere, stop and file an issue to move its views onto `/api/<path>`;
  do not work around it.
- **The prototype keeps each page's data in its own file**, such as `data/<page>.js` setting
  `window.VIEW.<page>`. If the data is inline in the HTML, stop and file a prototype issue to split
  it out; the loader below can only run files.

Then:

1. Point `fixture` at an empty object (`echo '{}'`) and run `parity check`. Every `unserved` line
   names a URL the app fetched. That list is the set of keys to write.
2. Copy `prototype-loader.ts` (beside this skill) to `design/fixtures/prototype.ts`, list the
   prototype's data files in it, and import `loadPrototype()` wherever you need the data. It runs
   the files in `node:vm` and returns `window`. It reads them from `design/prototype/`, so change
   `root` if the prototype lives elsewhere, and each file may only assign to `window.*`: the
   sandbox has no `document` or other browser globals.
3. Write one module per route (`design/fixtures/<route>.ts`) that maps the prototype's data to the
   app's wire type, ending `satisfies <WireType>`, and type-check it. Build the shared chrome (rail,
   palette, keymap) once in `chrome.ts` and reuse it in every route.
4. Merge the modules in `design/fixtures/views.ts` into one map, prefix each key with `/api`, and
   `console.log(JSON.stringify(map))`. Set `fixture` to run it.
5. A prototype field with no wire field is a gap. Report it (a to-app ticket) and leave it out;
   never invent a wire field to carry it.

Re-run `parity check` until no `unserved` line remains, then fix `data-mismatch` before anything else.

### Label

Create `prototype:<name>` in the designs repo and in the app repo before the first run (to-app
issues are filed in the app repo), and use the same value for `label`. Check `gh label list`
first.

### Designs repo `AGENTS.md`

Add this rule so the Open Design agent syncs the same way:

```markdown
## Syncing with the app

Read `design-sync.toml` before any sync work. Use the `design-sync` skill for sync work. If you
cannot load skills, read `<skills-repo>/skills/workflow/design-sync/SKILL.md` (replace
`<skills-repo>` with the absolute path of your skills checkout) and follow it.
```
