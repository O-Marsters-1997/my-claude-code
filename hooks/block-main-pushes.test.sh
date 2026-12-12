#!/usr/bin/env bash
set -u
HOOK="$(cd "$(dirname "$0")" && pwd)/block-main-pushes.sh"
fails=0

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
mkdir "$TMP/bin" "$TMP/on" "$TMP/off"
cat >"$TMP/bin/tp" <<'STUB'
#!/usr/bin/env bash
[ "$PWD" = "$TP_ON" ] && echo true || echo false
STUB
chmod +x "$TMP/bin/tp"
export TP_ON="$TMP/on"
export PATH="$TMP/bin:$PATH"
ON="$TMP/on"
OFF="$TMP/off"

check() {
	local name=$1 want=$2 cwd=$3 cmd=$4 got
	jq -nc --arg c "$cmd" --arg d "$cwd" '{tool_name: "Bash", cwd: $d, tool_input: {command: $c}}' | bash "$HOOK" >/dev/null 2>&1
	got=$?
	if [ "$got" -ne "$want" ]; then
		echo "FAIL: $name (want $want, got $got)"
		fails=$((fails + 1))
	fi
}

check "push origin main protected" 2 "$ON" "git push origin main"
check "push origin master protected" 2 "$ON" "git push origin master"
check "HEAD:main protected" 2 "$ON" "git push origin HEAD:main"
check "+main protected" 2 "$ON" "git push origin +main"
check "refs/heads/main protected" 2 "$ON" "git push origin feat:refs/heads/main"
check "--all protected" 2 "$ON" "git push --all origin"
check "--mirror protected" 2 "$ON" "git push --mirror origin"
check "-C into protected repo" 2 "$OFF" "git -C $ON push origin main"
check "cd into protected repo" 2 "$OFF" "cd $ON && git push origin main"

check "bare push" 2 "$OFF" "git push"
check "push origin" 2 "$OFF" "git push origin"
check "push origin HEAD" 2 "$OFF" "git push origin HEAD"
check "push -u origin only" 2 "$OFF" "git push -u origin"
check "chained unnamed push" 2 "$OFF" "git commit -m x && git push"

check "quoted main" 2 "$ON" "git push origin 'main'"
check "delete main" 2 "$ON" "git push origin --delete main"
check "colon-delete main" 2 "$ON" "git push origin :main"
check "push --tags origin" 2 "$OFF" "git push --tags origin"

check "push origin feature" 0 "$ON" "git push origin issue-1/foo"
check "push -u origin feature" 0 "$ON" "git push -u origin feat"
check "-C push origin branch" 0 "$ON" "git -C $ON push origin feat"
check "HEAD:feature" 0 "$ON" "git push origin HEAD:feat"
check "main unprotected" 0 "$OFF" "git push origin main"
check "branch named domain" 0 "$ON" "git push origin maintenance"
check "not a push" 0 "$ON" "git status"
check "commit message mentions push" 0 "$ON" "git commit -m 'git push origin main'"

[ "$fails" -eq 0 ] && echo "all passed"
exit "$fails"
