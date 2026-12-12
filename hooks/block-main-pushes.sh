#!/usr/bin/env bash
command -v jq >/dev/null || exit 0

INPUT=$(cat)
CMD=$(jq -r 'select(.tool_name == "Bash") | .tool_input.command // empty' <<<"$INPUT" 2>/dev/null)
[ -n "$CMD" ] || exit 0
dir=$(jq -r '.cwd // empty' <<<"$INPUT" 2>/dev/null)
[ -n "$dir" ] || dir=$PWD

resolve() {
	local p=${1/#\~/$HOME}
	case $p in
	/*) printf '%s' "$p" ;;
	*) printf '%s/%s' "$2" "$p" ;;
	esac
}

protected() {
	command -v tp >/dev/null || return 1
	[ "$(cd "$1" 2>/dev/null && tp config get guard.protect_main 2>/dev/null)" = true ]
}

deny() {
	printf 'Blocked: %s. Push from the worktree naming the remote and the branch: `git -C <worktree> push origin <branch>` (rules/git-push.md).\n' "$1" >&2
	exit 2
}

check_push() {
	local target=$1
	shift
	local pos=() all=0 tags=0 a ref
	while [ $# -gt 0 ]; do
		case $1 in
		--all | --mirror) all=1 ;;
		--tags) tags=1 ;;
		--repo | -o | --push-option | --receive-pack | --exec) shift ;;
		-*) ;;
		*) pos+=("$1") ;;
		esac
		shift
	done
	if [ $all = 1 ]; then
		protected "$target" && deny "git push --all/--mirror can update main in a protected repo"
		deny "git push --all/--mirror names no branch"
	fi
	[ $tags = 1 ] && [ ${#pos[@]} -le 1 ] && return
	if [ ${#pos[@]} -lt 2 ]; then deny "git push names no branch"; fi
	for a in "${pos[@]:1}"; do
		[ "$a" = HEAD ] && deny "git push origin HEAD names no branch"
		ref=${a#+}
		ref=${ref##*:}
		ref=${ref#refs/heads/}
		case $ref in
		main | master) protected "$target" && deny "pushing to $ref is blocked in this repo (guard.protect_main)" ;;
		esac
	done
}

segments=${CMD//&&/$'\n'}
segments=${segments//||/$'\n'}
segments=${segments//;/$'\n'}
segments=${segments//|/$'\n'}

while IFS= read -r seg; do
	read -ra t <<<"${seg//[()]/ }"
	i=0
	while [ $i -lt ${#t[@]} ] && [[ ${t[$i]} =~ ^([A-Za-z_][A-Za-z_0-9]*=.*|sudo|env|command|rtk|exec)$ ]]; do
		i=$((i + 1))
	done
	[ $i -lt ${#t[@]} ] || continue
	case ${t[$i]##*/} in
	cd)
		[ -n "${t[$((i + 1))]:-}" ] && dir=$(resolve "${t[$((i + 1))]}" "$dir")
		;;
	git)
		target=$dir
		i=$((i + 1))
		while [ $i -lt ${#t[@]} ]; do
			case ${t[$i]} in
			-C) target=$(resolve "${t[$((i + 1))]:-}" "$dir") && i=$((i + 2)) ;;
			-c) i=$((i + 2)) ;;
			-*) i=$((i + 1)) ;;
			*) break ;;
			esac
		done
		[ "${t[$i]:-}" = push ] && check_push "$target" "${t[@]:$((i + 1))}"
		;;
	esac
done <<<"$segments"
exit 0
