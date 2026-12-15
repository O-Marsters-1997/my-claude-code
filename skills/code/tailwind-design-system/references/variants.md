# Variant recipes and merging

A recipe is a function from variant props to one class string. Both tailwind-variants (`tv`) and
cva return plain strings, so recipes are framework-free; the framework reference shows how the
string reaches the element.

## The model

```ts
import { tv } from "./tv"; // the project's configured instance, see "Merge config"

export const button = tv({
  base: "inline-flex h-control items-center gap-2 rounded-sm px-3 text-ui font-medium focus-visible:shadow-focus",
  variants: {
    tone: {
      default: "bg-raised text-fg shadow-hairline hover:shadow-hairline-strong",
      primary: "bg-accent text-accent-on hover:bg-accent-hover",
      danger: "bg-raised text-s-failed-ink shadow-hairline-failed hover:bg-s-failed-soft",
    },
    size: { md: "", sm: "h-control-sm px-2.5 text-sm" },
  },
  compoundVariants: [{ tone: "primary", size: "sm", class: "font-semibold" }],
  defaultVariants: { tone: "default", size: "md" },
});
```

Order of concerns: base → variants → compound variants → defaults → the caller's `class`. Every
value is a token utility; a bracket value in a recipe means a missing token.

**Slots** style a multi-part component from one recipe, so the parts can't drift apart:

```ts
export const field = tv({
  slots: { root: "grid gap-1", label: "text-sm text-muted", input: "h-control rounded-sm px-2", hint: "text-xs text-meta" },
  variants: { invalid: { true: { input: "shadow-hairline-failed", hint: "text-s-failed-ink" } } },
});
const { root, label, input, hint } = field({ invalid: true });
// root(), label({ class: "…" }) …
```

cva has no slots. In a cva repo, write one recipe per part and share the variant prop.

## When a variant is worth adding

- The styling repeats in more than one place, and no existing variant fits. A one-off is a
  composition or a layout class at the call site.
- It expresses a meaning (`tone: "danger"`), not a single property (`red: true`). Boolean styling
  props are how a component grows a matrix nobody can reason about.
- Before: `<Badge class="bg-success text-success-on">` in five files. After: add `success` to the
  recipe and write `<Badge tone="success">`. If the colour token doesn't exist, add it first
  (`tokens.md`).

## Complete strings only

Tailwind finds classes by scanning source text. It never runs code, so it never sees a class
assembled from parts:

```ts
`bg-${tone}-soft`                                  // never generated
{ failed: "bg-s-failed-soft", done: "bg-s-done-soft" }[tone]  // both generated
```

Map props to full class strings, or use a recipe variant. To generate classes no file mentions,
use `@source inline("bg-s-{failed,done}-soft")` in the CSS, not a safelist in JS.

## Merge config

Both `tv` (with tailwind-merge installed) and `cn` resolve conflicts through tailwind-merge. It
classifies classes by name, and only knows Tailwind's default scales. A custom `text-ui` looks like
a text colour, so in `"text-ui text-fg"` the merge keeps the later "colour" and silently drops the
font size. `rounded-sm rounded-pill` survives as two classes, and CSS order decides the winner.
Nothing errors; the style just goes missing.

Register every custom token in an ambiguous namespace once, in the project's shared instance:

```ts
// tv.ts (tailwind-variants v3+)
import { createTV } from "tailwind-variants/config";

export const tv = createTV({
  twMergeConfig: {
    extend: {
      theme: {
        text: ["ui", "title", "display", "read"],
        radius: ["pill", "bubble"],
        shadow: ["hairline", "raised", "focus"],
        leading: ["ui", "read"],
        tracking: ["display"],
      },
    },
  },
});
```

```ts
// cn.ts (cva repos)
import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

const twMerge = extendTailwindMerge({ extend: { theme: { text: ["ui", "title"], radius: ["pill"] } } });
export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));
```

`createTV` and `twMergeConfig` come from `tailwind-variants/config`; the root entry and `/lite`
have no merge table. Every recipe imports the project's `tv`, never the package's.

Keys are theme names without the namespace prefix: `--text-ui` → `text: ["ui"]`,
`--radius-pill` → `radius: ["pill"]`, `--font-weight-book` → `"font-weight": ["book"]`. Custom
colours need no entry. Generate the lists from the theme file when the theme is generated, so a
new token can't skip registration.

Keep one test that pins the behaviour:

```ts
test("custom tokens survive merging", () => {
  expect(button({ tone: "primary" })).toContain("text-ui");
  expect(tv({ base: "rounded-sm" })({ class: "rounded-pill" })).toBe("rounded-pill");
});
```

## Overrides at the call site

Callers may pass `class`, and it merges last. The merge makes this safe; convention keeps it sane.
Call-site classes are for placement (margin, width, grid position). A recurring visual override is
a missing variant.
