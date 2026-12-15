# Tokens

Everything in this file is CSS. It applies unchanged in every framework.

## Namespaces decide what becomes a utility

A variable in `@theme` makes utilities only when its name starts with a Tailwind namespace. Any
other name is a plain CSS variable that happens to live in the theme block, and every use of it
becomes `w-(--rail-w)` or an arbitrary value.

| Namespace | Example token | Utilities it makes |
|---|---|---|
| `--color-*` | `--color-canvas` | `bg-canvas`, `text-canvas`, `border-canvas`, `fill-canvas`, … |
| `--font-*` | `--font-mono` | `font-mono` |
| `--text-*` | `--text-ui`, `--text-ui--line-height` | `text-ui` (size plus its paired line height) |
| `--font-weight-*` | `--font-weight-medium` | `font-medium` |
| `--tracking-*`, `--leading-*` | `--tracking-display` | `tracking-display` |
| `--spacing-*` | `--spacing-gutter` | `p-gutter`, `gap-gutter`, `w-gutter`, `inset-gutter`, … |
| `--container-*` | `--container-page` | `max-w-page`, `w-page`, `@container` sizes |
| `--breakpoint-*` | `--breakpoint-phone` | `phone:`, `max-phone:` |
| `--radius-*` | `--radius-pill` | `rounded-pill` |
| `--shadow-*`, `--inset-shadow-*`, `--drop-shadow-*` | `--shadow-hairline` | `shadow-hairline` |
| `--ease-*`, `--animate-*` | `--ease-out` | `ease-out`, `animate-…` |
| `--blur-*`, `--perspective-*`, `--aspect-*` | | `blur-…`, `perspective-…`, `aspect-…` |

There is no duration namespace. Motion durations stay plain variables used as
`duration-(--motion-fast)`; that is a reference, not an arbitrary value.

Put a value in `@theme` only if it should make utilities. Values only CSS reads (a JS-measured
height, a glyph fill percentage) go in `:root` or on the component.

## Two tiers

```css
@import "tailwindcss";

:root {
  /* primitives: raw values, never used in markup */
  --grey-0: oklch(0.997 0 0);
  --grey-95: oklch(0.185 0 0);
  --blue-55: oklch(0.55 0.17 258);
}

@theme inline {
  --color-*: initial;
  /* semantic: the only names markup sees */
  --color-canvas: var(--grey-0);
  --color-fg: var(--grey-95);
  --color-accent: var(--blue-55);
  --color-accent-on: var(--grey-0);
  --color-accent-soft: color-mix(in oklab, var(--color-accent), var(--color-canvas) 92%);
}
```

- **`@theme inline`** is required when a token's value contains `var()`. Plain `@theme` resolves
  the reference once, where the token is declared, so a theme switch further down the tree never
  reaches derived tokens like `accent-soft`. `inline` writes the expression into the utility, so
  it resolves on the element.
- **`@theme static`** emits every variable even when no class uses it. Use it only when JS or
  third-party CSS reads tokens at runtime.
- **Component tokens** (`--button-h`, `--glyph-size`) are opt-in. Add one when several parts of a
  component share a value, or when a parent needs a hook to set it (see `authoring.md`).
- Theme variables must be top level, not nested in selectors or media queries.

## Locking

```css
@theme inline {
  --color-*: initial;   /* no bg-red-500, text-zinc-400 … */
  --radius-*: initial;  /* only the radii defined below exist */
}
```

`--*: initial` wipes every namespace; static utilities like `flex` and `grid` survive. Lock after
the audit shows no default-palette classes remain, or the build silently drops those styles.

## OKLCH

`oklch(L C H)` is perceptually uniform: equal lightness steps look equal across hues, which HSL
does not manage (`hsl(120 50% 50%)` and `hsl(240 50% 50%)` look very different in brightness).
L runs 0 to 1, C from 0 (grey) to about 0.37, and H 0–360 (red ≈ 25, yellow ≈ 90, green ≈ 145,
blue ≈ 260). Derive tints with `color-mix(in oklab, …)` rather than hand-picking new values, so
a change to the base colour carries through.

## Pairs and contrast

Every surface that carries text has a named on-colour: `accent` / `accent-on`,
`s-failed-soft` / `s-failed-ink`. Components use the pair together, so contrast is designed once.
Never hand-mix a text colour inline (`text-[color-mix(…ink_30%)]`); that is an unnamed on-colour,
so make it a token.

Contrast is checked, not hoped for. Normal text needs 4.5:1 (WCAG AA), and large text (18.66px
bold or 24px) and UI glyphs need 3:1. The audit script resolves `oklch`, hex and `color-mix`
through `var()` chains and reports every text/surface pair it finds on one element, plus every
`-foreground`/`-on` token against its base.

## Layout tokens and sharing

Misalignment between regions (a header whose content edge doesn't line up with the main pane) is
almost always two sources of truth for one measurement. Name the relationship once:

```css
@theme {
  --container-page: 70rem;     /* max-w-page: header, main pane, footer */
  --spacing-gutter: 1.125rem;  /* px-gutter: the page's horizontal inset */
  --spacing-rail: 16.5rem;     /* w-rail and pl-rail on the content beside it */
}
```

Every region that must line up uses those utilities, preferably through one shell component or
`@utility page-container { max-width: var(--container-page); padding-inline: var(--spacing-gutter); margin-inline: auto; }`.
Before writing a literal, check the token set for the same value under any name. The audit's
`literal-equals-token` finding catches the misses (`max-w-[360px]` while `--panel-w: 360px`
exists).

## Adding a token

1. Does an existing semantic token cover it? Use it.
2. Is it a new meaning (a status, a surface), or a value already used twice? Add a semantic token.
   Add its on-colour if it carries text.
3. Is it a one-off layout measurement? An arbitrary value is fine. Check the token set first.

If the theme is generated, edit the source (DESIGN.md, `tokens.json`) and the generator, then
regenerate. The generator owns the namespace mapping: `space-4` in the spec becomes
`--spacing-4`, `page-w` becomes `--container-page`, and font weights become `--font-weight-*`.
Composite type styles (size + weight + tracking) map to `--text-*` with its `--line-height`,
`--font-weight` and `--letter-spacing` sub-properties, so `text-title` applies the whole style.

## Dark mode and themes

Switch themes by swapping primitives under a selector. Never sprinkle `dark:` through components:

```css
@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));

:root { color-scheme: light; --grey-0: oklch(0.997 0 0); --grey-95: oklch(0.185 0 0); }
[data-theme=dark] { color-scheme: dark; --grey-0: oklch(0.16 0 0); --grey-95: oklch(0.96 0 0); }
```

Set the attribute before first paint with an inline script in `<head>`. No framework provider is
needed, and it avoids the flash a provider's effect causes:

```html
<script>
  document.documentElement.dataset.theme =
    localStorage.theme ?? (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
</script>
```

A toggle only writes `localStorage.theme` and the attribute; the framework references show the
few lines it takes.

## Sharing a theme across packages

Put the theme in the UI package (`packages/ui/theme.css`) and `@import` it from each app's CSS.
Tailwind skips `node_modules` and gitignored files, so the app's stylesheet must point at the UI
package's sources: `@source "../../packages/ui/src";`, with the path relative to the CSS file.
