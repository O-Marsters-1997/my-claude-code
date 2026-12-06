# To prototype

Files the issue that brings the prototype in line with the app. Run from the app repo. Shared
rules (one open issue per direction, to-app wins, setup) are in [SKILL.md](SKILL.md).

1. Read the prototype's `design-sync.toml` for `label`. The designs repo is the GitHub remote of
   the prototype folder named in `design/manifest.toml`; pass it as `--repo <designs repo>` to
   every `gh` call that targets it.
2. Run `parity check`.
3. List open to-app issues in the app repo: `gh issue list --label <label> --state open`, keeping
   those titled `Sync to app:`. Every pair they name is deferred: leave it out of the checklist
   and list it under Deferred.
4. If no pair is left to list, file nothing; go to step 6.
5. File one issue in the designs repo with `gh issue create --repo <designs repo> --label <label>`.
   Title it `Sync to prototype: app@<short sha>`. Body:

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
6. Close every earlier open `Sync to prototype:` issue (`gh issue list --repo <designs repo>
   --label <label> --state open`, matching on title) with `gh issue close <n> --repo <designs repo>
   --comment "Superseded by <new issue URL>"`. When step 4 filed nothing, comment "Nothing left to
   sync" instead.
7. Print the new issue URL, or say nothing was filed.
