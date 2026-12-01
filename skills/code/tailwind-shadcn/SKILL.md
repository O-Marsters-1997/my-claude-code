---
name: tailwind-shadcn
description: >
  shadcn/ui + Tailwind CSS standards. Auto-detects the framework — React uses the shadcn CLI
  with Base UI primitives; Solid (Solid 2, solid-js 2.x with @solidjs/web) uses Kobalte directly
  with tailwind-variants and never the shadcn-solid CLI.
  TRIGGER — load BEFORE writing or editing any styling, not after: a `class=` or `className=`
  attribute is being added or changed; tailwind.config.*, globals.css, or anything under
  components/ui/ is touched; the prompt names Tailwind, shadcn, a variant, a design token, a
  CSS variable, a responsive breakpoint, dark mode, or a colour; or an arbitrary bracket value
  like [24px] or [#1a1a1a] is about to be written. Trigger on plain requests — "style this",
  "add a colour", "make this responsive", "match the other buttons" — the user will not say
  "Tailwind discipline"; the class attribute is the trigger.
  SKIP only when no styling and no component file is touched.
allowed-tools: Bash(npx shadcn@latest *), Bash(pnpm dlx shadcn@latest *), Bash(bunx --bun shadcn@latest *)
---

# Tailwind + shadcn/ui

Apply these patterns whether you're building new UI from scratch or refactoring existing code — the rules are the same either way.

## Detect framework first

This skill serves two ecosystems. Before doing anything, read `package.json` to detect which one you're in:

- **`react` / `react-dom` present → React mode.** Primitive layer is **Base UI**; the CLI is the official **`npx shadcn@latest`**. Gather project context by running:
  ```json
  npx shadcn@latest info --json
  ```
  Key fields: `tailwindVersion` (v4 uses `@theme inline`; v3 uses `tailwind.config.js`), `tailwindCssFile` (always edit this file for CSS variables — never create a new one), `aliases` (use the actual alias prefix for imports, never hardcode), `base` (the primitive layer).
- **`solid-js` present → Solid mode (Solid 2).** Primitive layer is **Kobalte**, used directly; variants use **`tailwind-variants`** (`tv`). There is **no component CLI**: never run or recommend `shadcn-solid` or Zaidan, which target Solid 1 and do not compile on Solid 2. Gather project context from `package.json`, the global CSS file, the project's UI components directory, and AGENTS.md or CLAUDE.md, which may restrict packages or fix class conventions. See [references/primitives-solid.md](./references/primitives-solid.md).

## Framework mode

| Concern               | React mode                                                         | Solid mode                                                                          |
| --------------------- | ------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| Primitive layer       | Base UI — see "Primitive layer APIs" below                         | Kobalte — see [references/primitives-solid.md](./references/primitives-solid.md)    |
| CLI                   | `npx shadcn@latest` — see [references/cli.md](./references/cli.md) | None — write components by hand; never `shadcn-solid`                               |
| Variants              | `cva` + `cn`                                                       | `tv` from `tailwind-variants` (its `class` key merges the caller's classes)         |
| JSX class attribute   | `className`                                                        | `class`                                                                             |
| Component composition | `asChild` + `Slot`                                                 | `<Dynamic>` from `@solidjs/web` / Kobalte polymorphic `as`                          |
| Lists                 | `.map(... key={})`                                                 | `<For each>` / `<For keyed={false}>`                                                |
| Props                 | destructure                                                        | read `props.x`; `omit(props, ...)` for the rest — never destructure                 |

**Normalization note (Solid mode):** the styling discipline below and the shared references (`theming.md`, `responsive.md`, `cva.md`) use React (`className`) syntax in their examples. In Solid mode, **read every `className` as `class`**, `cva` as `tv`, `cn(...)` as the `class` array/object form or `tv`'s `class` key, `.map(...)`+`key` as `<For each>`, and ignore React-only constructs (`React.*` types, `asChild`, `Slot`). Never write Solid 1 names (`splitProps`, `classList`, `solid-js/web`, `<Index>`). See [references/primitives-solid.md](./references/primitives-solid.md) for the Solid equivalents. The Tailwind/token discipline itself is identical in both modes.

---

## Principles

1. **Reusability first — exhaust existing options before writing any inline/custom component.** Work down this ladder in order:
   1. **Search what the project already has.** Scan the UI components directory (`resolvedPaths.ui` in React mode; the project's own components dir in Solid mode) for an existing component that fits.
   2. **Extend what exists.** If an existing component nearly fits and it makes semantic sense, reuse it. Add a new variant (`cva` in React, `tv` in Solid) **only when the styling will be reused in more than one place** — for a one-off, prefer composition or a class override. Don't reach for a variant by default; overusing variants adds complexity. See [references/cva.md](./references/cva.md).
   3. **Bring in an available component.** React: check the registry before writing custom UI — `npx shadcn@latest search`, community registries too. Solid: there is no registry; reach for a platform element (`<dialog>`, the `popover` attribute) or a Kobalte primitive per [references/primitives-solid.md](./references/primitives-solid.md).
   4. **Only then write custom code**, and consult the component docs first (`npx shadcn@latest docs <component>` in React mode; kobalte.dev in Solid mode) for the recommended reusable pattern.
2. **Compose, don't reinvent.** Settings page = Tabs + Card + form controls. Dashboard = Sidebar + Card + Chart + Table.
3. **Use built-in variants before custom styles.** `variant="outline"`, `size="sm"`, etc.
4. **Use semantic colors.** `bg-primary`, `text-muted-foreground` — never raw values like `bg-blue-500`.

---

## Critical Rules

These rules are always enforced.

### Colors

- **Never** use raw Tailwind palette values (`text-blue-500`, `bg-emerald-600`) in application code.
- **Never** hardcode hex/rgb/oklch values inline in className strings.
- **Use semantic tokens** for all color decisions: `bg-primary`, `text-destructive`, `border-border`.
- For status indicators with no matching token, use `Badge` variants first. If a reusable semantic token is needed (e.g. `--success`), add it to the theme.

### Spacing & layout

- **No `space-x-*` or `space-y-*`.** Use `flex` + `gap-*` instead. `space-y-4` → `flex flex-col gap-4`.
- **`size-*` when width = height.** `size-10` not `w-10 h-10`.
- **`truncate`** not `overflow-hidden text-ellipsis whitespace-nowrap`.

### Component styling

- **`className` is for layout, not overrides.** Acceptable: `max-w-md mx-auto mt-4`. Not acceptable: `bg-blue-100 text-blue-900 font-bold`.
- **Built-in variants first.** Exhaust `variant="outline"`, `variant="destructive"`, `size="sm"` before adding new ones.
- **Add a new variant sparingly** — only when a styling pattern repeats (used in more than one place) and no built-in fits. Edit the component source using `cva` (React) or `tv` (Solid). Not every component needs variants; a one-off doesn't warrant one. See [references/cva.md](./references/cva.md).

### Class merging

- **`cn()` for all conditional or merged classes** (React; in Solid use the `class` array/object form or `tv`'s `class` key). No `${isActive ? 'bg-primary' : 'bg-muted'}` in className.
- **No manual `z-index`** on overlay components (Dialog, Sheet, Popover, Tooltip, Drawer). They manage their own stacking.
- **No manual `dark:` overrides.** Semantic tokens handle theme switching via CSS variables.

---

## CSS Architecture

### Variables at `:root`

All color tokens are CSS custom properties on `:root` in the global CSS file (`tailwindCssFile` from project context). Never scatter variable definitions across component files.

```css
:root {
  --background: oklch(1 0 0);
  --foreground: oklch(0.145 0 0);
  --primary: oklch(0.205 0 0);
  --primary-foreground: oklch(0.985 0 0);
  --muted: oklch(0.97 0 0);
  --muted-foreground: oklch(0.556 0 0);
  /* ... see references/theming.md for the full token set */
}
```

**OKLCH:** `oklch(lightness chroma hue)` — perceptually uniform, so equal chroma values look equally saturated across hues. Prefer it over HSL.

### Map variables to Tailwind

With **Tailwind v4**, register every CSS variable via `@theme inline`:

```css
@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  /* ... see references/theming.md for the full mapping */
  --radius-sm: calc(var(--radius) - 4px);
  --radius-md: calc(var(--radius) - 2px);
  --radius-lg: var(--radius);
  --radius-xl: calc(var(--radius) + 4px);
}
```

### Apply base styles

```css
@layer base {
  * {
    @apply border-border;
  }
  body {
    @apply bg-background text-foreground;
  }
}
```

Do not double-wrap: inside `@layer` blocks, use utility classes (`bg-background`) or `var(--background)` directly — never `oklch(var(--background))`.

---

## Adding Theme Tokens

Before reaching for an arbitrary value or a raw Tailwind color:

```
Need a color or spacing unit →
  Does a semantic token cover it?            → use it
  Does a Tailwind default utility cover it?  → use it
  Is this a one-off pixel nudge?             → arbitrary is fine: [3px]
  Will this value appear in more than once?  → add a token
```

See [references/theming.md](./references/theming.md) for the full custom color and spacing token workflow, naming conventions, and the complete token table.

---

## Components & CLI

### React mode

> Run all CLI commands with the project's package runner (`npx` / `pnpm dlx` / `bunx --bun`) — from `packageManager` in project context.

```bash
npx shadcn@latest add button card dialog
npx shadcn@latest add @magicui/shimmer-button   # from a community registry
```

**Preview before installing** with `--dry-run` / `--diff` — see [references/cli.md](./references/cli.md). Full registry surface available: `search`, `docs`, `info`.

**After adding, always read the added files** and verify correct composition: check for missing sub-components, incorrect nesting, and violations of the Critical Rules above.

### Solid mode

No CLI. Write the component in the project's UI directory: Tailwind + `tv` for styling, and a Kobalte primitive (`@kobalte/core/<name>`) only when the component needs focus trapping, ARIA patterns, keyboard nav or positioning. Read the primitive's page on kobalte.dev first. See [references/primitives-solid.md](./references/primitives-solid.md) for the `tv` pattern and when Kobalte earns its weight.

### Primitive layer APIs

**React mode — Base UI.** Key differences from Radix to keep in mind:

- **Composition:** use the `render` prop, not `asChild`. `<DialogTrigger render={<Button />}>Open</DialogTrigger>`
- **Select:** requires an `items` prop on the root; `defaultValue` for placeholder is `null` in the items array.
- **ToggleGroup / Accordion:** use `multiple` boolean instead of `type="multiple"`; `defaultValue` is always an array.
- **Slider:** accepts a plain number for a single thumb (`defaultValue={50}`), not an array.

**Solid mode — Kobalte.** The primitive APIs, composition (`as` prop), and the bundle-weight discipline that governs _when_ to reach for a Kobalte primitive at all are covered in [references/primitives-solid.md](./references/primitives-solid.md). Read it before adding any interactive Solid component.

---

## Workflow

1. **Detect framework & get project context** — read `package.json` (React vs Solid), then gather context per "Detect framework first" above (React: `npx shadcn@latest info --json`; Solid: `package.json`, the global CSS file, AGENTS.md/CLAUDE.md).
2. **Check existing components first** — check what's already in the UI directory (`resolvedPaths.ui` in React; the project's components dir in Solid). Don't import components that haven't been added, and don't re-add ones already installed.
3. **Find the component** —
   - _React:_ `npx shadcn@latest search` to discover components (community registries too), then `npx shadcn@latest docs <component>`; use `--dry-run` / `--diff` to preview.
   - _Solid:_ decide between a platform element, a hand-rolled component, or Kobalte per [references/primitives-solid.md](./references/primitives-solid.md); read the kobalte.dev page for any primitive used.
4. **Install or write** — `npx shadcn@latest add <component>` (React). Solid: write the component; if `@kobalte/core` or `tailwind-variants` is not yet a dependency, say so and check the project's package rules before adding it.
5. **Review added files** — read every added or written file; fix composition issues, icon imports, and alias paths.
6. **Apply styling rules** — use semantic tokens, the variant pattern (`cva` + `cn` in React, `tv` in Solid), and mobile-first responsive styles per the Critical Rules above. Where the project keeps named state classes, keep them.
7. **Format & lint** — detect the project formatter from `package.json` scripts and run it on every changed file. A non-zero exit is a blocking failure — do not declare the task done until it passes. See [references/formatting.md](./references/formatting.md) for the detection heuristic and per-tool commands.

---

## CVA vs cn

See [references/cva.md](./references/cva.md) for the full guide. In Solid mode, `tv` replaces both; see [references/primitives-solid.md](./references/primitives-solid.md).

**Quick rule:**

- `cva` lives in component definitions — it encodes what variants a component supports.
- `cn` lives at call sites — it merges incoming `className` with cva output and handles conditionals.

```tsx
const buttonVariants = cva("inline-flex items-center ...", {
  variants: { variant: { default: "bg-primary ...", outline: "border ..." } },
  defaultVariants: { variant: "default" },
});

function Button({ className, variant, ...props }) {
  return (
    <button className={cn(buttonVariants({ variant }), className)} {...props} />
  );
}
```

---

## Responsive Design

See [references/responsive.md](./references/responsive.md) for breakpoint reference and patterns.

**Key rules:**

- Write **base (mobile) styles first**, then layer breakpoint modifiers upward: `sm:`, `md:`, `lg:`.
- **Flex by default.** `flex flex-col` for vertical stacks, `flex` for horizontal.
- **Grid only when genuinely two-dimensional** — real rows _and_ columns (data tables, calendar grids). Never use grid as a substitute for flex on a single axis.

```tsx
// Good: flex column on mobile, row on desktop
<div className="flex flex-col gap-4 md:flex-row md:items-center">
```

---

## References

**Shared (both modes):**

- [references/theming.md](./references/theming.md) — Full OKLCH token table, `@theme inline` mapping, adding custom tokens
- [references/cva.md](./references/cva.md) — `cva` vs `cn`, variant patterns, compound variants
- [references/responsive.md](./references/responsive.md) — Breakpoints, flex/grid decision guide, common responsive patterns

**React mode:**

- [references/cli.md](./references/cli.md) — `npx shadcn@latest`: adding, previewing, searching registries, docs, project info

**Solid mode:**

- [references/primitives-solid.md](./references/primitives-solid.md) — Solid 2 authoring idioms, `tailwind-variants`, Kobalte primitive APIs, and when Kobalte earns its weight

**Tooling:**

- [references/formatting.md](./references/formatting.md) — Formatter detection heuristic and per-tool commands (Biome, Prettier+ESLint, ESLint-only)
