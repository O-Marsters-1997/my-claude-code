# Worktrees

Before the first edit in a git repo, run `git -C <repo> branch --show-current`. On `main` or
`master` in the primary checkout, create a worktree first with
`tp new <branch> --base origin/main --current`, then edit only inside it. Use absolute paths into
the worktree for every Read, Edit and Bash call; `cd` does not persist.

A `block-main-edits` hook denial means you skipped this step. Run `tp new` and redo the edit there.
Do not ask the user whether to lift the block, and never create `claude-main-ok` yourself.

Exception: a repo whose own memory or instructions say to work on main (the `designs` prototype
repo). That is per repo, never a default.
