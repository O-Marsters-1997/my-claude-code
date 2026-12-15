# React

How the design system's class strings reach elements in React 19. Tokens, recipes and merge config
are in the shared references; only the React mechanics are here.

## Class attribute and merging

React's attribute is `className`, a single string; it accepts no arrays or objects and does no
merging. The convention is a `cn` helper (clsx plus the project's configured tailwind-merge, see
`variants.md` § Merge config). With `tv`, the recipe's `class` key replaces `cn` at the component
boundary.

```tsx
import type { ComponentProps } from "react";
import type { VariantProps } from "tailwind-variants";
import { button } from "./button.recipe";

type ButtonProps = ComponentProps<"button"> & VariantProps<typeof button>;

export function Button({ className, tone, size, ...props }: ButtonProps) {
  return <button data-slot="button" className={button({ tone, size, class: className })} {...props} />;
}
```

cva equivalent: `className={cn(buttonVariants({ tone, size }), className)}`. The caller's
`className` always goes last.

- Destructure the variant props out before spreading, or `tone="primary"` lands on the DOM as an
  attribute.
- React 19 passes `ref` as an ordinary prop; `forwardRef` is unnecessary.
- `data-slot="…"` on each part of a compound component (`card-header`, `card-title`) gives parents
  a stable, documented hook (`*:data-[slot=card-title]:…`) instead of a class reach.

## Conditional classes

```tsx
<div className={cn("flex gap-2", selected && "bg-selected", className)} />
```

Never `className={`flex ${selected ? "bg-selected" : ""}`}`: there's no merge, and every
conditional becomes a string-building bug. A condition that recurs belongs in a recipe variant.

## Composition

How one component renders as another depends on the primitive library:

- **Radix / shadcn classic:** `asChild` with `<Slot>`, which merges the child's `className`.
- **Base UI (shadcn current):** the `render` prop: `<DialogTrigger render={<Button />} />`.

Either way, the recipe's classes must reach the rendered element. Check the DOM once.

## Lists

`items.map((item) => <Row key={item.id} … />)`. The key is identity, never the index, when rows
reorder.

## Theme toggle

The `<head>` script in `tokens.md` sets the initial theme. The toggle only writes it, with no
provider and no context:

```tsx
function ThemeToggle() {
  const flip = () => {
    const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    localStorage.theme = next;
  };
  return <Button tone="default" onClick={flip} aria-label="Toggle theme">…</Button>;
}
```

In Next.js, put the head script in `app/layout.tsx` with `suppressHydrationWarning` on `<html>`,
because the attribute differs from the server render.

## Testing recipes

Recipes are plain functions. Test them without rendering (see the merge test in `variants.md`).
Render-test only what the component adds: data attributes, ARIA, slot wiring.
