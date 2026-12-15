# Migrating from Tailwind v3 to v4

Run the official codemod first, `npx @tailwindcss/upgrade` (Node 20+, on a clean branch), then
work this list. Browser floor for v4: Safari 16.4, Chrome 111, Firefox 128.

## Configuration

| v3 | v4 |
|---|---|
| `tailwind.config.*` `theme.extend` | `@theme { --color-*: … }` in CSS (`tokens.md`) |
| `@tailwind base; @tailwind components; @tailwind utilities;` | `@import "tailwindcss";` |
| `darkMode: "class"` | `@custom-variant dark (&:where(.dark, .dark *));` or a `data-theme` selector |
| `content: [...]` | automatic detection, plus `@source "<path>"` for packages outside the app |
| `safelist` | `@source inline("…")` |
| plugins adding utilities | `@utility name { … }` |
| `theme()` in CSS | `var(--color-…)`, or `--spacing(4)` / `--alpha(var(--color-fg) / 50%)` |
| `require("tailwindcss-animate")` | `--animate-*` tokens with `@keyframes` in `@theme`, and `starting:` for entry |
| `container` config options | `@utility container { … }` |
| `bg-[--x]` | `bg-(--x)` |
| `!font-bold` | `font-bold!` |
| `bg-opacity-50` | `bg-fg/50` |

## Defaults that change how things look

The codemod can't decide these. Check each visually:

- `border` and `divide` default to `currentColor`, not grey-200. Add a colour everywhere.
- `ring` is 1px (was 3px) and `currentColor`. Use `ring-3` to keep the old weight.
- Scale renames: `shadow-sm` → `shadow-xs`, `shadow` → `shadow-sm`, and the same shift for
  `rounded`, `blur` and `drop-shadow`. `outline-none` → `outline-hidden`.
- `space-*` and `divide-*` use a new selector. Prefer `gap`.
- `hover:` applies only on devices that can hover.
- Stacked variants apply left to right (`*:first:` rather than `first:*:`).
- Buttons get `cursor: default`. Restore `cursor-pointer` in the button recipe if wanted.
- Placeholder text uses the current colour at 50%, not grey-400.
- `size-*` replaces `w-* h-*` pairs. This is not a break, but worth doing while you're there.

## Order of work

1. Codemod, build, fix compile errors.
2. Move tokens into `@theme` with Tailwind namespaces, and `@theme inline` where values use `var()`.
3. Fix the visual defaults above, component by component.
4. Run the audit (`audit.md`) and harden from there. Lock namespaces last.
