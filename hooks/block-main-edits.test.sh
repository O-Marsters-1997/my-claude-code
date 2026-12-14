#!/usr/bin/env bash
set -u
HOOK="$(cd "$(dirname "$0")" && pwd)/block-main-edits.sh"
fails=0

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
MAIN="$TMP/main"
LINKED="$TMP/linked"
git init -q -b main "$MAIN"
git -C "$MAIN" -c user.name=t -c user.email=t@t commit -q --allow-empty -m init
git -C "$MAIN" worktree add -q "$LINKED" -b other
git -C "$MAIN" branch feat
printf '.claude/*\n' >"$MAIN/.gitignore"

mkdir "$TMP/bin-true" "$TMP/bin-false"
printf '#!/bin/sh\necho true\n' >"$TMP/bin-true/tp"
printf '#!/bin/sh\necho false\n' >"$TMP/bin-false/tp"
chmod +x "$TMP"/bin-*/tp
NOTP="$TMP/bin-none"
mkdir "$NOTP"
for c in bash jq git dirname find; do ln -s "$(command -v $c)" "$NOTP/$c"; done

check() {
	local name=$1 want=$2 path=$3 file=$4 got
	jq -nc --arg f "$file" '{tool_name: "Edit", tool_input: {file_path: $f}}' | PATH="$path:$PATH" bash "$HOOK" >/dev/null 2>&1
	got=$?
	if [ "$got" -ne "$want" ]; then
		echo "FAIL: $name (want $want, got $got)"
		fails=$((fails + 1))
	fi
}

check "edit on main" 2 "$TMP/bin-true" "$MAIN/a.go"
check "new file in new dir on main" 2 "$TMP/bin-true" "$MAIN/new/dir/a.go"
check "gitignored file on main" 0 "$TMP/bin-true" "$MAIN/.claude/handoffs/a.md"
check "linked worktree" 0 "$TMP/bin-true" "$LINKED/a.go"
git -C "$MAIN" switch -q feat
check "other branch" 0 "$TMP/bin-true" "$MAIN/a.go"
git -C "$MAIN" switch -q main
check "protect_main false" 0 "$TMP/bin-false" "$MAIN/a.go"
check "outside a repo" 0 "$TMP/bin-true" "$TMP/loose.txt"
jq -nc --arg f "$MAIN/a.go" '{tool_name: "Edit", tool_input: {file_path: $f}}' | PATH="$NOTP" "$(command -v bash)" "$HOOK" >/dev/null 2>&1 ||
	{ echo "FAIL: tp missing"; fails=$((fails + 1)); }
touch "$MAIN/.git/claude-main-ok"
check "escape file fresh" 0 "$TMP/bin-true" "$MAIN/a.go"
touch -t 202001010000 "$MAIN/.git/claude-main-ok"
check "escape file stale" 2 "$TMP/bin-true" "$MAIN/a.go"

[ "$fails" -eq 0 ] && echo "ok"
exit "$fails"
