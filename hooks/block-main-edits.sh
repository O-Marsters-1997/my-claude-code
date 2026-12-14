#!/usr/bin/env bash
command -v jq >/dev/null || exit 0
command -v tp >/dev/null || exit 0

INPUT=$(cat)
file=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty' <<<"$INPUT" 2>/dev/null)
[ -n "$file" ] || exit 0

dir=$(dirname "$file")
while [ ! -d "$dir" ] && [ "$dir" != / ]; do dir=$(dirname "$dir"); done

gd=$(git -C "$dir" rev-parse --absolute-git-dir 2>/dev/null) || exit 0
gc=$(git -C "$dir" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || exit 0
[ "$gd" = "$gc" ] || exit 0

branch=$(git -C "$dir" branch --show-current 2>/dev/null)
case $branch in main | master) ;; *) exit 0 ;; esac

git -C "$dir" check-ignore -q -- "$file" 2>/dev/null && exit 0

[ "$(cd "$dir" && tp config get guard.protect_main 2>/dev/null)" = true ] || exit 0
[ -z "$(find "$gd/claude-main-ok" -mmin -60 2>/dev/null)" ] || exit 0

printf 'Blocked: editing %s on %s in the primary checkout, which squash merges leave out of sync with origin. Run `tp new <branch> --base origin/main --current` and work in that worktree. Only the user can lift this for an hour, by running `! touch %s/claude-main-ok` themselves; do not create that file.\n' "$file" "$branch" "$gd" >&2
exit 2
