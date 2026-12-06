# To prototype

Files the issue that brings the prototype in line with the app. Run from the app repo. Shared
rules (one open issue per direction, to-app wins, setup) are in [SKILL.md](SKILL.md).

1. Run `parity check`. If every pair passes, say so and stop.
2. Read the prototype's `design-sync.toml` for `label`. The designs repo is the GitHub remote of
   the prototype folder named in `design/manifest.toml`.
3. List open to-app issues in the app repo: `gh issue list --label <label> --state open`. Every
   pair they name is deferred: leave it out of the checklist and list it under Deferred.
4. File one issue in the designs repo with `gh issue create --label <label>`. Title it
   `Sync to prototype: app@<short sha>`. Body:

   ```markdown
   App commit: <full sha of the app HEAD>

   ## Pairs

   ### <pair id>
   - [ ] <mismatch line, as `parity check` printed it>
   - [ ] <next mismatch line>

   ## Deferred

   - <pair id>: named in <app repo>#<to-app issue>
   ```

   Omit Deferred when it is empty. Keep one `###` block per pair, one checkbox per mismatch line.
5. Close every earlier open `Sync to prototype:` issue with
   `gh issue close <n> --comment "Superseded by <new issue URL>"`.
6. Print the new issue URL.
