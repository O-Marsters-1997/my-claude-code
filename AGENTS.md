# Agent instructions

## Hooks are written in Go

New hooks and rewrites of existing ones go in Go, not shell. Put each one as a rule in
`tools/guard` (or a sibling module under `tools/` when it is unrelated to git guarding), built to
`~/.claude/bin/` by `setup.sh` and registered by command in `settings.shared.json`.

Follow the `go-idiomatic` skill, and `go-testing` for tests. A hook reads its payload from stdin,
exits 0 to allow and 2 with the reason on stderr to deny, and fails open on malformed input.

Existing shell hooks in `hooks/` are migrated when they are next changed, not in bulk.
