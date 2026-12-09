# apply-app

Cuts the open to-app parent into child tickets in the app repo. Conventions (one open issue per
direction, `design/prototype-ref`, labels) are in [SKILL.md](SKILL.md).

## 1. Find the parent

Take the open to-app issue labelled `prototype:<name>`. If there is none, say so and point at
`/design-sync to-app`. Read its prototype commit and feature label. If the body has no prototype
commit, stop and ask.

## 2. Check it is still pending

If the parent's prototype commit is at or behind `design/prototype-ref`
(`git -C <prototype path> merge-base --is-ancestor <commit> <ref>`), the app already built it. Close the parent as done
and stop.

## 3. Gather the evidence

- `parity direction`. Ticket the pairs it reports `app-behind`, and `both` too, because to-app wins.
- The design diff and the `DESIGN.md` diff, as recorded in the parent.
- `design/manifest.toml`, which maps each prototype screen or component to a story or route. Use
  it to find the code a changed prototype file affects.
- Component names, from the manifest's `[[pair.element]]` entries. A changed class that an element
  maps names its component. A changed shared class with no mapping, or an `unmapped prototype` line
  from `parity check`, is a manifest gap or a new component.

A changed prototype file with no manifest entry gets a ticket to add the manifest pair, or a
question to the user. Ignore changes under `snapshots/`.

Then check each pair's fixture. A `data-mismatch` line from `parity check --pair <id>` means the
two sides render different data, so none of that pair's other lines can be trusted. Cut a fixture
ticket for that pair, which builds the fixture from the prototype's `data/*.js` (see Like for
like in SKILL.md), and block its route ticket on it. Leave that pair's mismatch lines out of its
route ticket, because they will change once the data matches.

Also cut a ticket for each overlay or state the prototype changed that has no `[[pair.state]]`
yet: palette, key sheet, menus, dialogs, collapsed rail, composer.

## 4. Cut the children

One ticket per pair, so each is one reviewable PR. Merge pairs only when they share a component and
can't change separately. Write each with `file-issue`, labelled with the parent's feature label,
including:

- a title that names the outcome (`Match the ticket card to the new prototype`)
- what changed, from the diff, noting both screen sizes
- the prototype files and the manifest target, read from the manifest
- for a route pair, its top-level layout blocks: the prototype classes that give the page its
  structure (`.ins-grid`, `.slots`, `.tk-tabs`). The ticket adds them to that pair's `required`
  in `design/manifest.toml` first and maps each with a `[[pair.element]]`, so a page missing its
  structure fails the check instead of warning
- acceptance criteria: the frontend definition of done holds, plus:
  - `parity check --pair <id>` exits 0 with the layout blocks in the pair's `required`.
  - The PR body pastes that run's `--summary` output. Without it the PR stays draft and does not close
    this ticket (see Conventions in SKILL.md).
  - Mismatch lines at ticket time: <pasted `parity check --pair <id>` output>
- the line ``Acceptance check: `parity check --pair <id>` `` on its own, which /implement and
  `fleet reconcile` gate `done` and close on
- `Blocked by` wherever one ticket changes a shared component another uses

Token and `DESIGN.md` changes that affect many screens get their own ticket first, and the rest are
blocked by it. A new component gets its own ticket, with a story, and its users are blocked by it.

A child left open from an earlier parent and linked on this one is the ticket for its pair. Do not
cut a second one.

End with a ticket blocked by all the others that moves `design/prototype-ref` to the parent's
prototype commit. Add `Closes #<parent>` to it.

## 5. Report

List the children with URLs, any manifest gaps, and any pair that differs for a reason the diff
doesn't explain. Finish by pointing at `/fleet dispatch <label>`.
