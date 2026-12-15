# Solid 2 + Kobalte + tailwind-variants (Solid mode)

> Solid mode only. Solid mode means Solid 2: `solid-js` 2.x with `@solidjs/web`. The styling discipline is shared: [responsive.md](./responsive.md) here, and tokens and recipes in the tailwind-design-system skill. Those examples use React syntax; this file gives the Solid equivalents. The primitive layer is **Kobalte**, used directly. Variants use **`tailwind-variants`** (`tv`). There is no component CLI: shadcn-solid and Zaidan target Solid 1 and generate code that does not compile on Solid 2, so never run or recommend them.

If the project has `node_modules/solid-js/CHEATSHEET.md`, read it before writing Solid code; it is the installed version's own reference and outranks this file.

---

## Authoring idioms — React → Solid 2

| React (in the shared references) | Solid 2 equivalent |
|---|---|
| `className="..."` | `class="..."` |
| `className={cn(a, cond && b)}` | `class={[a, { b: cond }]}` (array + object forms), or the `tv` call's `class` key |
| `function C({ className, ...props })` (destructure) | read `props.class`; `omit(props, "class", "variant")` for the rest — **never destructure props**, it breaks reactivity |
| `{...props}` spread | `{...rest}` (the result of `omit`) |
| `asChild` + `<Slot>` | Kobalte polymorphic **`as` prop**, or `<Dynamic component={...}>` from `@solidjs/web` |
| `items.map(x => <li key={x.id}>)` | `<For each={items}>{x => <li>...</li>}</For>` (`<For keyed={false}>` when the value, not identity, changes) |
| `React.ComponentProps<"button">` | `ComponentProps<"button">` from `solid-js` |
| `React.ButtonHTMLAttributes<...>` | `JSX.ButtonHTMLAttributes<HTMLButtonElement>` from `@solidjs/web` |

Solid 1 names that no longer exist, so never write them: `splitProps` (now `omit`), `mergeProps` (now `merge`), `classList` (now `class={{...}}`), `solid-js/web` (now `@solidjs/web`), `<Index>` (now `<For keyed={false}>`), `<Suspense>` (now `<Loading>`).

Icons: use **`lucide-solid`**, never `lucide-react`.

---

## Variants with tailwind-variants

`tv` plays the role `cva` plays in React. It takes one config object, and its call accepts a `class` key, so the caller's classes merge in without a separate `cn()`. When `tailwind-merge` is installed, `tv` resolves conflicts through it, but custom tokens must be registered first or they are silently dropped; when a variant is worth adding, and the `createTV` merge config, are in the tailwind-design-system skill (`references/variants.md`).

```tsx
import { omit, type ComponentProps } from "solid-js"
import { tv, type VariantProps } from "tailwind-variants"

const button = tv({
  base: "inline-flex items-center justify-center gap-2 rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
  variants: {
    variant: {
      default:     "bg-primary text-primary-foreground hover:bg-primary/90",
      destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
      outline:     "border border-input bg-background hover:bg-accent hover:text-accent-foreground",
    },
    size: { default: "h-10 px-4 py-2", sm: "h-9 px-3", icon: "size-10" },
  },
  defaultVariants: { variant: "default", size: "default" },
})

type ButtonProps = ComponentProps<"button"> & VariantProps<typeof button>

export function Button(props: ButtonProps) {
  const rest = omit(props, "class", "variant", "size")
  return (
    <button
      class={button({ variant: props.variant, size: props.size, class: props.class })}
      {...rest}
    />
  )
}
```

Read variant props as `props.variant` inside JSX so they stay reactive. For multi-part components (a card with header and body), use `tv`'s `slots` rather than one `tv` per part. `compoundVariants` works as it does in `cva`.

**Adding a variant:** if the project already has a `tv()` for the component, add the key there. If the component toggles named classes by hand, follow the project's convention first; propose moving it to `tv` only when the variants multiply.

---

## Kobalte primitive APIs

Kobalte is the headless primitive layer (the Solid analogue of Radix and Base UI). Version 2 is the Solid 2 line; check `@kobalte/core` in `package.json` before importing.

- **Compound components** with a `.Root` and parts, e.g. `Dialog.Root` / `Dialog.Trigger` / `Dialog.Content`.
- **Polymorphism** via the `as` prop on most primitives (`<Dialog.Trigger as={Button}>`), not `asChild`.
- **Overlays** (Dialog, Popover, Tooltip, Select) manage their own portal and stacking. Don't add manual `z-index`.
- Read the component's page on kobalte.dev before wiring it: controlled and uncontrolled props and part names differ per component.
- Style parts with `tv` slots, and style state through Kobalte's `data-*` attributes (`data-[expanded]:`, `data-[highlighted]:`) rather than mirrored signals.

**Import per subpath, never the barrel:**

```tsx
import { Select } from "@kobalte/core/select"      // ✅ per-component subpath
import * as Kobalte from "@kobalte/core"            // ❌ barrel — pulls everything
```

---

## When to reach for Kobalte

Solid's value is a tiny runtime, and headless libraries erode the bundle when adopted wholesale. **Weight should be proportional to interaction complexity.** Work down this list for every interactive piece:

```
Adding a component →
  Styled wrapper around native elements                 → hand-roll it: Tailwind + tv, zero Kobalte
  (button, badge, card, breadcrumb, separator, input,
   label, alert, skeleton, table)?
  Covered by a platform feature (<dialog> + showModal(),  → use the platform; it brings focus and
  the popover attribute, <details>)?                        dismissal for free
  Needs focus trapping, ARIA patterns, keyboard nav,      → use Kobalte; the weight is earned
  positioning or typeahead (select, combobox, menu
  with submenus, tooltip, datepicker)?
```

Practices:
- **Per-subpath imports** (`@kobalte/core/select`), never the barrel.
- **Lazy-load heavy interactive components** (datepicker, combobox) with `lazy()` under `<Loading>` so they stay out of the initial bundle.
- **Respect the project's dependency rules.** If AGENTS.md or an ADR fixes the allowed packages, adding `@kobalte/core` or `tailwind-variants` is a dependency change: say so and get it agreed before installing.
