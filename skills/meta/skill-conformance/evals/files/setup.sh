#!/usr/bin/env bash
set -euo pipefail

usage="usage: setup.sh <typo|add-rule|conflict|up-to-date|full-group> <dest>"
scenario=${1:?$usage}
dest=${2:?$usage}
case $scenario in typo|add-rule|conflict|up-to-date|full-group) ;; *) echo "$usage" >&2; exit 2 ;; esac

here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$dest"
dest=$(cd "$dest" && pwd)
skills=$dest/skills-repo
app=$dest/go-app
rm -rf "$skills" "$app"

export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.com
export GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.com
g() { git -c commit.gpgsign=false -c core.hooksPath=/dev/null -c init.defaultBranch=main "$@"; }
commit() {
  g -C "$1" add -A
  GIT_AUTHOR_DATE=$2 GIT_COMMITTER_DATE=$2 g -C "$1" commit -q -m "$3"
  g -C "$1" rev-parse HEAD
}
put() { mkdir -p "$skills/skills/go/$1"; cp "$here/skills/$2" "$skills/skills/go/$1/SKILL.md"; }

mkdir -p "$skills"
g init -q "$skills"
g -C "$skills" remote add origin https://github.com/example/skills.git

put go-general go-general.md
put go-errors go-errors.v1.md
put go-http go-http.v1.md
c1=$(commit "$skills" 2026-10-01T10:00:00Z "Add go-general, go-errors and go-http")

put go-errors go-errors.v2.md
c2=$(commit "$skills" 2026-10-08T10:00:00Z "go-errors: fix typos")

if [[ $scenario != typo ]]; then
  put go-errors go-errors.v3.md
  c3=$(commit "$skills" 2026-10-15T10:00:00Z "go-errors: require %w when wrapping")
fi

if [[ $scenario == conflict || $scenario == up-to-date ]]; then
  put go-http go-http.v2.md
  c4=$(commit "$skills" 2026-10-22T10:00:00Z "go-http: keep the request context on the handler")
fi

cp -R "$here/go-app" "$app"
g init -q "$app"
g -C "$app" remote add origin https://github.com/example/go-app.git
mkdir -p "$app/.claude/skills"
for s in go-general go-errors go-http; do ln -s "$skills/skills/go/$s" "$app/.claude/skills/$s"; done
printf '.claude/skills/\n' > "$app/.gitignore"

case $scenario in
  typo)       set -- "$c1" "$c1" "$c1" ;;
  add-rule)   set -- "$c1" "$c2" "$c1" ;;
  conflict)   set -- "$c1" "$c3" "$c1" ;;
  up-to-date) set -- "$c1" "$c3" "$c4" ;;
  full-group) set -- "$c1" "$c1" "$c1" ;;
esac
cat > "$app/.skill-conformance.json" <<EOF
{
  "skillsRepo": "github.com/example/skills",
  "skills": {
    "go-general": { "commit": "$1" },
    "go-errors": { "commit": "$2" },
    "go-http": { "commit": "$3" }
  }
}
EOF
commit "$app" 2026-10-02T10:00:00Z "$(printf 'Initial app\n\nCo-Authored-By: Claude <noreply@anthropic.com>')" >/dev/null

echo "skills repo: $skills"
echo "consuming repo: $app"
g -C "$skills" log --oneline
