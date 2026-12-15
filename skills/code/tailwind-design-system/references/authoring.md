# Authoring house components and custom CSS

## Components own their internals

A component's inner structure (its pseudo-elements, slots, child classes) is private. A parent
that writes `[&_.glyph::before]:size-3` couples itself to markup it doesn't own: the child's next
refactor silently breaks the parent, and the child's own variants stop describing what it looks
like.

Change a child from outside in one of three ways, in this order:

1. **A prop or variant** on the child: `<Glyph size="sm">`.
2. **A CSS custom property the child exposes**: a component token, read inside the child with
   a fallback.

   ```css
   .glyph::before { width: var(--glyph-size, 14px); height: var(--glyph-size, 14px); }
   ```
   ```html
   <span class="[--glyph-size:12px]"> … </span>   <!-- or a recipe class that sets it -->
   ```
3. **A data attribute the child documents** (`data-size="sm"`) that its own CSS styles.

`[&_…]` stays legitimate inside one component, aimed at its own slots, and for content you don't
render (Markdown output, a third-party widget). The audit counts reaches into other components.

## Custom CSS: `@utility` before `@layer components`

```css
@utility hairline {
  box-shadow: inset 0 0 0 1px var(--color-border);
}
@utility page-container {
  max-width: var(--container-page);
  margin-inline: auto;
  padding-inline: var(--spacing-gutter);
}
```

`@utility` classes take variants (`hover:hairline`, `md:page-container`), sort with built-ins, and
merge predictably. Classes in `@layer components` take no variants and can't be `@apply`-ed.
Reserve `@layer components` for CSS utilities express badly (multi-part pseudo-element glyphs,
`::view-transition-*` rules), and write it with tokens only.

`@apply` is for styling markup you don't control. In your own components, the recipe is the
abstraction.

A repeated arbitrary shadow such as `shadow-[inset_0_0_0_1px_var(--color-border)]` is either a
`--shadow-*` token or an `@utility`. Pick the token when it should merge against other shadows,
and the utility when it composes on top of one.

## State from attributes

Style state from the attributes the element already carries. Every headless library (Kobalte,
Radix, Base UI, React Aria, Ark) sets `data-*` or `aria-*` for open, selected, disabled, invalid
and highlighted states, so the styling works whichever one renders it:

```
aria-invalid:shadow-hairline-failed   data-expanded:bg-selected   aria-disabled:opacity-55
group-data-[collapsed]/rail:hidden    peer-aria-checked:text-fg   has-[input:focus-visible]:shadow-focus
```

Register a selector you repeat as a variant instead of retyping it:

```css
@custom-variant collapsed (&:where([data-collapsed] *, [data-collapsed]));
@custom-variant fine-pointer (@media (hover: hover) and (pointer: fine));
```

## Accessibility built in

- `focus-visible:`, never bare `focus:`, for focus rings. Use `outline-hidden` (not
  `outline-none`) when a ring replaces the outline, so forced-colours mode still shows one.
- Gate motion with `motion-safe:` (or `motion-reduce:` to strip it), including `animate-*` and
  view transitions.
- Where colour alone carries meaning (status dots), add a `forced-colors:` style or a non-colour
  cue.
- Hit areas meet a minimum size token (`min-h-hit`), not just the visual size.

## Entry and exit transitions without JS

`starting:` (`@starting-style`) animates an element's first frame, and `transition-discrete`
lets `display` and overlay take part:

```
transition-[opacity,translate,display] transition-discrete duration-(--motion-base)
opacity-100 translate-y-0 starting:opacity-0 starting:translate-y-1
```

This works for `[popover]`, `<dialog open>` and conditionally rendered nodes alike.

## Container queries for components

A component's layout should follow the space it gets, not the viewport. Mark the wrapper
`@container` (or `@container/card`) and style with `@md:` / `@max-sm:`. Keep viewport
breakpoints for page shells.

## CSS outside the main stylesheet

Vue/Svelte/Astro `<style>` blocks and CSS modules are compiled separately and can't see the theme.
Start them with `@reference "../app.css";` before using `@apply` or `@variant`. Better still,
avoid them, along with Sass and Less: Tailwind v4 is the preprocessor, and when you do need CSS,
write it with `var(--color-*)`.
