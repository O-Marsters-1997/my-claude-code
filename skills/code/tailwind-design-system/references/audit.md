# Audit

## Run

```bash
node <skill-dir>/scripts/audit.ts \
  --theme packages/ui/src/theme.css --css packages/ui/app.css \
  apps/web/src packages/ui/src
```

- `--theme`: every file holding `@theme` or `:root` tokens. Repeat the flag for several.
- `--css`: other global CSS to read for variable references.
- Positional arguments are source directories. `node_modules`, `dist`, dot-directories and
  `*.test.*`, `*.spec.*` and `*.stories.*` files are skipped.
- `--json` prints the summary and findings as JSON.

It needs Node 22.18+ or Bun, with no install. It reads files and never writes.

## What each check means

| Check | Severity | What it found | Usual fix |
|---|---|---|---|
| `merge` | 1 | Custom tokens in ambiguous namespaces with no tailwind-merge registration | One shared `createTV` / `extendTailwindMerge` config (`variants.md`) |
| `dynamic` | 1 | Utilities built by interpolation (`bg-${x}`), which Tailwind never generates | Map to complete strings or a variant |
| `contrast` | 2 | Text/surface pairs under 4.5:1 | Fix the token or pair a proper on-colour (`tokens.md`) |
| `theme-inline` | 2 | `var()` tokens in plain `@theme` while a selector switches themes | Move them to `@theme inline` |
| `reach` | 3 | `[&_.x]` / `[&_[data-x]]` selectors restyling another component | Prop, variant or exposed custom property (`authoring.md`) |
| `arbitrary-visual` | 4 | Bracket values for colour, type, radius, shadow or motion | New token or `@utility` |
| `literal-equals-token` | 4 | A bracket value equal to an existing token in a compatible namespace | Use the token |
| `repeated-literal` | 5 | Layout bracket values used more than once | Name the relationship as a token |
| `no-utility` | 5 | `@theme` variables outside Tailwind namespaces | Rename into a namespace, or move to `:root` |
| `unused` | 6 | Theme tokens nothing references | Delete, or find where a literal should have used it |
| `palette` | 6 | The default colour namespace isn't locked | `--color-*: initial` once palette classes reach 0 |

## Triage before reporting

The script finds candidates. Check each theme before calling it a defect:

- **literal-equals-token**: equal values can mean different things. `h-[30px]` equal to
  `--tree-row` is a finding only if that element is a tree row. Otherwise it may be a new token.
- **contrast**: a failing pair may be decorative (a status glyph, not text) or large text that
  needs only 3:1. Say which.
- **reach**: a reach into Markdown output or a third-party widget is allowed. Count only reaches
  into your own components.
- **repeated-literal**: grid templates repeated inside one component are one decision, not a
  shared token. Look for the same value across components.
- **unused**: a token can be read by JS or generated for a sibling package; grep before calling
  it dead.

Reproduce one instance of every severity-1 finding before reporting it. For `merge`, call the
recipe and show the dropped class.

## Report

Lead with the script's summary line, then group findings into hardening themes, most severe
first. Give each theme the count, two or three concrete `file:line` examples, and the fix
direction:

```
Summary: unregisteredMergeTokens=14  contrastFailures=3  reaches=35  arbitraryVisual=166 …

1. Merge config (bug): 14 custom tokens unregistered; button drops text-ui in every tone.
2. Contrast: meta on hover 4.08:1, …
3. Hairline borders: 33 arbitrary inset shadows → one --shadow-hairline family.
4. Layout tokens: max-w-[360px] ×3 duplicates --panel-w; --page-w is defined but never used.
…
```

Then offer to turn each theme into a ticket with /to-tickets, or file-issue for a single one.
Never file tickets without asking.

## Hardening loop

Audit, then tickets, then fix each ticket in build mode, then re-audit. Each fix PR includes the
before and after summary lines; a number that didn't fall means the fix didn't land. Lock the
palette last, once `paletteClasses=0`.
