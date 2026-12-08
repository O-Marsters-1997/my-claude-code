# to-app

Files the one open issue that brings the app in line with the prototype, closing any older one as
superseded. Conventions (one open issue per direction, to-app wins, sync commits, labels) are in
[SKILL.md](SKILL.md).

Issue title: `Design sync to-app: <prototype commit short sha>`.

## 1. Locate both sides

- In the app repo: the prototype path is in `design/manifest.toml`, and the app is the current repo.
- In the prototype folder: read `design-sync.toml`. `app_repo` is where the issue is filed and
  `app_path` is the checkout to read `design/prototype-ref` and `design/manifest.toml` from.

If the prototype has uncommitted changes, ask the user to commit them first, because the diff can't
see them.

## 2. Build the diff

1. Take the prototype's `HEAD` as the prototype commit.
2. Diff `design/prototype-ref..HEAD` in the prototype repo, leaving out commits that carry a
   `Design-Sync:` trailer, and diff `DESIGN.md` over the same range. Ignore `snapshots/`, which holds
   copies of the app and not design.
3. Run `parity direction` from the app repo and keep the `app-behind` and `both` pairs. A `both`
   pair is included because to-app wins.
4. If nothing remains, say so and stop without filing.
5. Run `parity check --summary` for those pairs. Any pair with a `data-mismatch` is not ready to
   ticket from its mismatch lines. List it in the parent as needing a fixture built from the
   prototype's data (see Like for like in SKILL.md), and quote mismatch lines only from pairs
   where both sides render the same data.

## 3. File the parent

File it in the app repo with `file-issue`. The body holds:

- the prototype commit (full sha) and the `design/prototype-ref` it was diffed from
- the design diff summary, sync commits excluded, and the `DESIGN.md` diff
- the `parity direction` pairs it covers

Labels: `prototype:<name>` and a feature label `project:design-<YYYY-MM-DD>`. Create the feature
label if missing, checking `gh label list` first.

## 4. Supersede the open parent

Find the older open to-app issue with `gh issue list --repo <app_repo> --label prototype:<name>
--state open` and the to-app title, excluding the issue just filed. Do this after filing, so each
link resolves.

- Close it as superseded, linking the new parent.
- Close its children that are not started (still `status:backlog` or `status:ready`) as superseded.
- Leave children that are in progress or in review open. Comment on each with a link to the new
  parent, and list them in the new parent's body, so `apply` folds them in.

## 5. Report

The new parent's URL, what was closed as superseded, and which in-progress children were linked.
Point at `/design-sync apply` in the app repo.
