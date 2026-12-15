# Solid

How the design system's class strings reach elements in Solid. Tokens, recipes and merge config
are in the shared references; only the Solid mechanics are here.

## Version check

```bash
grep -E '"(solid-js|@solidjs/web)"' package.json
```

This file is written for **Solid 2** (`solid-js` 2.x, `@solidjs/web`). On Solid 1.x, translate
with this table, which also lists the names to never write in a Solid 2 repo:

| Solid 2 | Solid 1.x |
|---|---|
| `class={["a", { b: on() }]}` | `class="a" classList={{ b: on() }}` |
| `omit(props, "class", "tone")` | `splitProps(props, ["class", "tone"])` |
| `merge(defaults, props)` | `mergeProps(defaults, props)` |
| `import … from "@solidjs/web"` | `import … from "solid-js/web"` |
| `<For each keyed={false}>` | `<Index each>` |

If `node_modules/solid-js/CHEATSHEET.md` exists, it outranks this file.

## The rule that differs from React: read props in JSX

A Solid component runs once. A recipe call in the component body runs once too, and its class
string freezes at the first props:

```tsx
export function Button(props: ButtonProps) {
  const cls = button({ tone: props.tone });           // frozen: tone changes never apply
  return <button class={cls} />;
}
```

Call the recipe inside the JSX expression, which is a tracking scope, so it re-runs when a prop it
reads changes:

```tsx
import { omit, type ComponentProps } from "solid-js";
import type { VariantProps } from "tailwind-variants";
import { button } from "./button.recipe";

type ButtonProps = ComponentProps<"button"> & VariantProps<typeof button>;

export function Button(props: ButtonProps) {
  const rest = omit(props, "class", "tone", "size");
  return (
    <button
      data-component="button"
      class={button({ tone: props.tone, size: props.size, class: props.class })}
      {...rest}
    />
  );
}
```

- Never destructure props; it reads them once and breaks reactivity. `omit` returns a live view
  of the rest.
- Omit the variant props before spreading, or `tone` lands on the DOM.
- Route the caller's `class` through the recipe's `class` key, not a class array. Solid 2's
  `class` arrays and objects join strings but don't merge, so an array keeps
  `rounded-sm rounded-pill` both and lets CSS order pick the winner.

## Conditional classes

For a one-off condition with no conflict, the native forms are fine:
`class={["flex gap-2", { "bg-selected": selected() }]}`. A condition that recurs, or one that
conflicts with a base class, belongs in a recipe variant: `row({ selected: selected() })`.

## Kobalte state attributes

Kobalte sets `data-expanded`, `data-highlighted`, `data-selected`, `data-disabled`,
`data-invalid`, `data-checked` and `data-pressed` on its parts. In v4, target them directly
(`data-expanded:bg-selected`, `data-disabled:opacity-45`); the old `@kobalte/tailwindcss` `ui-`
plugin is unnecessary. Prefer these to your own boolean props, since they also track keyboard and
pointer state Kobalte manages.

## Composition

Kobalte parts take an `as` prop to render as another element or component. For your own
polymorphic components, use `<Dynamic component={…}>` from `@solidjs/web`. Either way, pass the
recipe class to the rendered element, not a wrapper.

## Lists

`<For each={items()}>{(item) => <Row item={item} />}</For>`. Use `<For keyed={false}>` when values
change in place and identity doesn't matter.

## Theme toggle

The `<head>` script in `tokens.md` sets the initial theme. The toggle writes the attribute; no
context or store needed:

```tsx
const flip = () => {
  const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
  document.documentElement.dataset.theme = next;
  localStorage.theme = next;
};
<Button onClick={flip} aria-label="Toggle theme">…</Button>
```

## Testing recipes

Recipes are plain functions. Test them with the project's runner without rendering (see the
merge test in `variants.md`). Story files are a good place to render every variant once and
check the DOM classes in a browser test.
