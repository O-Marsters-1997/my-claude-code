#!/usr/bin/env bash
# Wire my-claude-code into ~/.claude/ and ~/.codex/
# Safe to re-run after pulling changes on any machine.
set -e

REPO="$(cd "$(dirname "$0")" && pwd)"
CLAUDE=~/.claude

BRANCH="$(git -C "$REPO" branch --show-current)"
if [ "$BRANCH" != main ] && [ "${SETUP_ALLOW_BRANCH:-}" != 1 ]; then
  echo "setup.sh: $REPO is on '${BRANCH:-detached HEAD}', not main. Running it here repoints ~/.claude at this checkout and regenerates settings.json from it." >&2
  echo "Run it from the main checkout, or set SETUP_ALLOW_BRANCH=1 to do this deliberately." >&2
  exit 1
fi
echo "setup.sh: wiring from $REPO ($BRANCH @ $(git -C "$REPO" rev-parse --short HEAD))"

mkdir -p "$CLAUDE"

link() { ln -sfn "$REPO/$1" "$CLAUDE/$1"; }

link hooks
link commands
link rules
link statusline-command.sh
link RTK.md
link CLAUDE.md

install_link() {
  local target="$1" source="$2"
  mkdir -p "$(dirname "$target")"
  if [ -e "$target" ] || [ -L "$target" ]; then
    if [ "$(readlink "$target")" != "$source" ] && [ "$(readlink "$target")" != "${3:-}" ]; then
      echo "setup.sh: keeping existing $target; inspect it before replacing with $source" >&2
      return
    fi
  fi
  ln -sfn "$source" "$target"
}

install_link "$CLAUDE/agents/implementation.md" "$REPO/agents/implementation.md"
install_link "$CLAUDE/skills/implement" "$REPO/skills/workflow/implement"
install_link "$CLAUDE/skills/code-review" "$REPO/skills/code/code-review"
OPENCODE_CONFIG="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
install_link "$OPENCODE_CONFIG/agents/implementation.md" "$REPO/agents/opencode/implementation.md" "$REPO/agents/implementation.md"
install_link "$OPENCODE_CONFIG/skills/implement" "$REPO/skills/workflow/implement"
install_link "$OPENCODE_CONFIG/skills/code-review" "$REPO/skills/code/code-review"

ln -sfn "$REPO/githooks/post-merge" "$(git -C "$REPO" rev-parse --path-format=absolute --git-common-dir)/hooks/post-merge"

mkdir -p "$CLAUDE/bin"
(cd "$REPO/tools/reflect" && go build -ldflags "-X main.library=$REPO" -o "$CLAUDE/bin/reflect" ./cmd/reflect)
echo "reflect: built $CLAUDE/bin/reflect"
(cd "$REPO/tools/fleet" && go build -ldflags "-X main.Version=$(git -C "$REPO" describe --tags --always --dirty) -X main.Commit=$(git -C "$REPO" rev-parse --short HEAD) -X main.Date=$(date -u +%Y-%m-%d)" -o "$CLAUDE/bin/fleet" ./cmd/fleet)
echo "fleet: built $CLAUDE/bin/fleet"
(cd "$REPO/tools/parity" && go build -ldflags "-X main.Version=$(git -C "$REPO" describe --tags --always --dirty) -X main.Commit=$(git -C "$REPO" rev-parse --short HEAD) -X main.Date=$(date -u +%Y-%m-%d)" -o "$CLAUDE/bin/parity" ./cmd/parity)
echo "parity: built $CLAUDE/bin/parity"
if (cd "$REPO/tools/parity" && go run github.com/playwright-community/playwright-go/cmd/playwright install chromium); then
  echo "parity: installed chromium"
else
  echo "parity: chromium install failed; parity check will not run until it succeeds" >&2
fi
mkdir -p ~/.local/bin
ln -sfn "$CLAUDE/bin/fleet" ~/.local/bin/fleet
echo "fleet: linked ~/.local/bin/fleet"
ln -sfn "$CLAUDE/bin/parity" ~/.local/bin/parity
echo "parity: linked ~/.local/bin/parity"
ln -sfn "$CLAUDE/bin/reflect" ~/.local/bin/reflect
echo "reflect: linked ~/.local/bin/reflect"
if [ -x "$CLAUDE/bin/reflect" ]; then
  mkdir -p "$CLAUDE/completions"
  for shell in zsh bash; do
    "$CLAUDE/bin/reflect" completion "$shell" > "$CLAUDE/completions/reflect.$shell"
    rc=~/."${shell}rc"
    line="[ -f $CLAUDE/completions/reflect.$shell ] && source $CLAUDE/completions/reflect.$shell"
    if [ -f "$rc" ] && ! grep -qF "completions/reflect.$shell" "$rc"; then
      printf '\n%s\n' "$line" >> "$rc"
    fi
  done
  echo "reflect: installed shell completion"
fi

git config --global core.hooksPath "$REPO/githooks/global"

if [ "${1:-}" = "--reflect" ]; then
  mkdir -p "$CLAUDE/agents"
  link agents/reflect-reviewer.md
fi

SETTINGS="$CLAUDE/settings.json"
USER_SETTINGS="$CLAUDE/settings.user.json"

if [ ! -f "$USER_SETTINGS" ]; then
  if [ -f "$SETTINGS" ]; then
    jq 'del(.permissions, .hooks, .statusLine, .enabledPlugins, .autoMode)' "$SETTINGS" > "$USER_SETTINGS"
  else
    echo '{}' > "$USER_SETTINGS"
  fi
  echo "settings.user.json: seeded"
fi

merged=$(jq -s '.[0] * .[1]' "$REPO/settings.shared.json" "$USER_SETTINGS")
if [ -f "$SETTINGS" ] && ! diff -q <(jq -S . "$SETTINGS") <(jq -S . <<<"$merged") >/dev/null; then
  cp -L "$SETTINGS" "$SETTINGS.bak"
  echo "settings.json: changes below (< old, > new); old copy at $SETTINGS.bak. Move any < lines you want to keep into settings.shared.json or settings.user.json"
  diff <(jq -S . "$SETTINGS.bak") <(jq -S . <<<"$merged") || true
fi
rm -f "$SETTINGS"
printf '%s\n' "$merged" > "$SETTINGS"
echo "settings.json: generated from settings.shared.json + settings.user.json"

CODEX="${CODEX_HOME:-$HOME/.codex}"
mkdir -p "$CODEX"
CODEX_HOOKS="$CODEX/hooks.json"
CODEX_USER_HOOKS="$CODEX/hooks.user.json"
if [ ! -f "$CODEX_USER_HOOKS" ]; then
  if [ -f "$CODEX_HOOKS" ]; then
    cp "$CODEX_HOOKS" "$CODEX_USER_HOOKS"
  else
    printf '{}\n' > "$CODEX_USER_HOOKS"
  fi
  echo "Codex hooks.user.json: seeded"
fi
jq -s '.[0] as $shared | .[1] as $user | ($shared * $user) | .hooks = (reduce ((($shared.hooks // {}) + ($user.hooks // {})) | keys[]) as $event ({}; .[$event] = (($shared.hooks[$event] // []) + ($user.hooks[$event] // []))))' "$REPO/codex/hooks.json" "$CODEX_USER_HOOKS" > "$CODEX_HOOKS.tmp"
mv "$CODEX_HOOKS.tmp" "$CODEX_HOOKS"
echo "Codex hooks.json: generated from codex/hooks.json + hooks.user.json; review new hooks with /hooks"

echo "Done. Install plugins manually if on a new machine (skill-creator, gopls-lsp)."
