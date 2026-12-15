---
name: tailwind-design-system
description: >-
  Tailwind CSS v4 design-system architecture for any framework (React and Solid references
  included): the theme file, token tiers and namespaces, OKLCH colour and contrast pairs, shared
  layout tokens, variant recipes (tailwind-variants or cva) and their tailwind-merge config, and
  rules for authoring house components. Two modes, build and audit; audit runs a bundled script
  that ranks a system's defects. TRIGGER — load BEFORE writing, not after: an `@theme`,
  `@utility`, `@custom-variant`, `@source` or `@import "tailwindcss"` block is written or
  changed; a token is added, renamed or generated (DESIGN.md, DTCG JSON, a tokens script); a
  `tv()` or `cva()` recipe or a component in the shared UI package is created; tailwind-merge
  or `createTV` config is touched; a project moves from tailwind.config.* to v4. Trigger on plain
  requests like "add a brand colour", "set up dark mode", "the header and main pane don't
  line up", "audit the design system", "harden our tokens", "standardise these buttons".
  For class work inside an existing system, or shadcn and Kobalte primitives, use
  tailwind-shadcn.
---

# Tailwind Design System (v4)

A design system is the layer under the markup: the theme file, the tokens in it, the variant
recipes built on them, and the rules house components follow. Everything here is CSS or plain
strings, so it holds in any framework. The framework only decides how a class string reaches the
element, which the reference covers. Day-to-day class work in an existing system belongs to
**tailwind-shadcn**.

## Framework selection — do this first

Read the `package.json` nearest the file being edited (in a monorepo, not the root one):

- `react` / `react-dom` / `next` → load `references/react.md`
- `solid-js` / `@solidjs/*` → load `references/solidjs.md`
- anything else → the principles below alone; don't ask

Load only the matching reference. They differ on `class` vs `className`, how a caller's classes
reach the root element, and composition (`asChild` vs `as`). Applying React habits in Solid breaks
reactivity, not just styling.

## Modes

**Build** — creating or extending a system: a token, a theme, a recipe, a house component. Work
from the principles and the topic reference they name.

**Audit** — diagnosing an existing system. Run the bundled script, then follow
`references/audit.md` to triage and report:

```bash
node <skill-dir>/scripts/audit.ts --theme <theme.css> [--css <global.css>] <src-dir>...
```

It ranks merge-config gaps, contrast failures, cross-component reaches, arbitrary visual values,
literals that duplicate tokens, repeated layout literals, tokens that make no utility, and unused
tokens. Audit diagnoses only; it never edits.

**Hardening an existing system** runs both modes in order: audit, turn each finding theme into a
ticket, fix each ticket in build mode, re-run the audit and confirm the numbers fell. The summary
line is stable between runs, so paste it into each PR.

## Principles

1. **One source of truth for tokens.** If the theme file is generated (from DESIGN.md, DTCG JSON,
   Figma), change the source and the generator, never the output. The generator must emit
   Tailwind namespaces (`--spacing-*`, `--container-*`, `--font-weight-*`), because a token outside
   a namespace makes no utility and every use becomes an arbitrary value. → `references/tokens.md`
2. **Two tiers.** Primitives (raw OKLCH ramps) are plain variables in `:root` and never appear in
   markup. Semantic tokens in `@theme` are the only ones utilities see. Add a component token
   (`--button-h`) only when several parts of one component share a value, or a parent needs a
   hook to set it. A token that references another variable goes in `@theme inline`, or theme
   switching never reaches the element.
3. **Lock the namespaces you own.** `--color-*: initial` removes `bg-red-500` and the rest, so an
   off-system colour fails to build instead of drifting in. Do the same for any scale the system
   fully defines (radius, shadow, text).
4. **Pair surfaces with on-colours and verify them.** Every surface that carries text gets a
   named on-colour (`accent` / `accent-on`). Contrast is checked, not assumed: the audit computes
   WCAG ratios for every pair it can see together.
5. **Name layout tokens for the relationship, not the element.** `--container-page`,
   `--spacing-gutter`, `--spacing-rail`. Every region that must line up (header, main pane,
   footer) uses the same token, ideally through one shared shell. Before writing any literal,
   look for a token with that value under any name; `max-w-[360px]` next to `--panel-w: 360px` is
   two sources of truth.
6. **Arbitrary values are for one-off layout only.** Colour, type, radius, shadow, motion and
   control sizes always come from tokens; an arbitrary value there is a missing token. One-off
   grid templates and `(--var)` references to runtime CSS variables are fine. A literal used twice
   becomes a token.
7. **Variants live in recipes.** Use tailwind-variants (`tv`) by default: slots and built-in
   merging remove whole bug classes. Repos already on cva keep cva with `cn`. Class names are
   always complete strings, because Tailwind scans text and never sees `bg-${tone}-600`.
   → `references/variants.md`
8. **Configure the merge, every time.** Callers may override classes, but tailwind-merge only
   knows Tailwind's default scale names. A custom `text-ui` reads as a colour and is silently
   dropped next to `text-fg`. Register every custom token in an ambiguous namespace (`text`,
   `shadow`, `radius`, `font-weight`, `leading`, `tracking`) in one shared config, and keep a test
   that base and variant classes survive together.
9. **Components own their internals.** A parent changes a child only through its props, its
   variants, or CSS custom properties the child exposes (`--glyph-size`), never with
   `[&_.child::before]:…`. Reusable single-class styles are `@utility`, so variants work on them.
   Keep `@layer components` for CSS utilities express badly (pseudo-element glyphs), tokens only.
   → `references/authoring.md`
10. **State and accessibility are built into primitives.** Style state from `data-*` and `aria-*`
    attributes, which every headless library sets. Use `focus-visible:`, `motion-safe:` for
    animation, and `forced-colors:` where colour carries meaning. Size components with container
    queries (`@container`, `@md:`), not viewport breakpoints.

## References

| File | Read when |
|---|---|
| `references/tokens.md` | adding, renaming, generating or theming tokens; dark mode; layout tokens; contrast |
| `references/variants.md` | writing a `tv`/`cva` recipe; deciding whether a variant is worth it; merge config |
| `references/authoring.md` | writing a house component, `@utility`, `@custom-variant`; monorepo `@source` |
| `references/audit.md` | running or reporting an audit; turning findings into tickets |
| `references/migration.md` | moving from Tailwind v3 or `tailwind.config.*` to v4 |
| `references/react.md` | React project (loaded by framework selection) |
| `references/solidjs.md` | Solid project (loaded by framework selection) |
