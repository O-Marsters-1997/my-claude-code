# Apply to prototype

Applies the open `Sync to prototype:` issue. Run in the prototype folder, by a session there or by
the Open Design agent. Shared rules are in [SKILL.md](SKILL.md).

1. Read `design-sync.toml`, then take the open issue labelled `label`. Its body gives the app
   commit.
2. If that commit is not newer than `app_ref` (`git -C <app_path> merge-base --is-ancestor
   <issue commit> <app_ref>` succeeds), the work is already applied: close the issue as done
   and stop. If the commit is not in the app checkout, stop and ask the user to update it.
3. Plan the pairs and wait for one OK before editing. Do not stop again after it.
4. Apply each checklist line to the prototype's CSS or markup, keeping one prototype class per app
   component so a later `parity check` can match them. Tick the box as each line lands. Skip
   Deferred pairs.
5. When `parity` and the app checkout at `app_path` are available, run `parity check --pair <id>`
   from the app repo for each pair touched, until it passes. Otherwise say the check was skipped.
6. Write `app_ref` as SKILL.md's Conventions say, using the issue's app commit, then make one
   commit holding the prototype edits and that `design-sync.toml` change, with the trailer.
7. Close the issue with a comment linking the commit.
