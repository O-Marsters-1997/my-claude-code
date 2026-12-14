# Git push

Always name the remote and the branch in the same command: `git -C <absolute worktree path> push
origin <branch>`. Never a bare `git push`, `git push origin`, or `HEAD` as the destination.

Shell `cd` does not persist between Bash calls, so an implicit push goes from whatever directory
the call starts in, which is often the main checkout on `main`. Naming the branch and passing the
path with `-C` makes the target independent of where the call runs. Get the branch from
`git -C <path> branch --show-current` before pushing, never from memory.
