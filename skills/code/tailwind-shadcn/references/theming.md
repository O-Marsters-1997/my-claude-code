# Theming — shadcn token names

> shadcn components (React mode) reference these exact variable names, so a project using them keeps this naming. How to add, generate, lock, pair-check and dark-mode tokens is design-system work: load the **tailwind-design-system** skill (`references/tokens.md`). In Solid mode the CSS is identical; read `className` as `class`.

## Full Token Table

| CSS Variable | Tailwind utility | Purpose |
|---|---|---|
| `--background` | `bg-background`, `text-background` | Page background |
| `--foreground` | `text-foreground` | Default body text |
| `--card` | `bg-card` | Card surfaces |
| `--card-foreground` | `text-card-foreground` | Text on cards |
| `--surface` | `bg-surface` | Secondary surfaces (panels, sidebars) |
| `--surface-foreground` | `text-surface-foreground` | Text on secondary surfaces |
| `--primary` | `bg-primary` | Primary buttons, key actions |
| `--primary-foreground` | `text-primary-foreground` | Text on primary backgrounds |
| `--secondary` | `bg-secondary` | Secondary actions |
| `--secondary-foreground` | `text-secondary-foreground` | Text on secondary backgrounds |
| `--muted` | `bg-muted` | Disabled states, subtle fills |
| `--muted-foreground` | `text-muted-foreground` | Placeholder, subtext, captions |
| `--accent` | `bg-accent` | Hover highlights |
| `--accent-foreground` | `text-accent-foreground` | Text on hover highlights |
| `--destructive` | `bg-destructive`, `text-destructive` | Errors, delete actions |
| `--destructive-foreground` | `text-destructive-foreground` | Text on destructive backgrounds |
| `--border` | `border-border` | Default borders |
| `--input` | `border-input` | Input field borders |
| `--ring` | `ring-ring` | Focus rings |
| `--chart-1` … `--chart-5` | `bg-chart-1` etc. | Data visualization palette |
| `--radius` | `rounded-sm`, `rounded-md`, `rounded-lg`, `rounded-xl` | Global border radius scale |

---

## Complete globals.css Template (Tailwind v4)

```css
@import "tailwindcss";

:root {
  /* Surfaces */
  --background:          oklch(1 0 0);
  --foreground:          oklch(0.145 0 0);
  --card:                oklch(1 0 0);
  --card-foreground:     oklch(0.145 0 0);
  --surface:             oklch(0.97 0 0);
  --surface-foreground:  oklch(0.205 0 0);

  /* Interactive */
  --primary:             oklch(0.205 0 0);
  --primary-foreground:  oklch(0.985 0 0);
  --secondary:           oklch(0.97 0 0);
  --secondary-foreground: oklch(0.205 0 0);
  --accent:              oklch(0.97 0 0);
  --accent-foreground:   oklch(0.205 0 0);

  /* Feedback */
  --destructive:         oklch(0.577 0.245 27.325);
  --destructive-foreground: oklch(0.985 0 0);

  /* UI chrome */
  --muted:               oklch(0.97 0 0);
  --muted-foreground:    oklch(0.556 0 0);
  --border:              oklch(0.922 0 0);
  --input:               oklch(0.922 0 0);
  --ring:                oklch(0.708 0 0);

  /* Global radius */
  --radius:              0.625rem;

  /* Charts */
  --chart-1: oklch(0.646 0.222 41.116);
  --chart-2: oklch(0.6 0.118 184.704);
  --chart-3: oklch(0.398 0.07 227.392);
  --chart-4: oklch(0.828 0.189 84.429);
  --chart-5: oklch(0.769 0.188 70.08);
}

@theme inline {
  --color-background:          var(--background);
  --color-foreground:          var(--foreground);
  --color-card:                var(--card);
  --color-card-foreground:     var(--card-foreground);
  --color-surface:             var(--surface);
  --color-surface-foreground:  var(--surface-foreground);
  --color-primary:             var(--primary);
  --color-primary-foreground:  var(--primary-foreground);
  --color-secondary:           var(--secondary);
  --color-secondary-foreground: var(--secondary-foreground);
  --color-accent:              var(--accent);
  --color-accent-foreground:   var(--accent-foreground);
  --color-destructive:         var(--destructive);
  --color-destructive-foreground: var(--destructive-foreground);
  --color-muted:               var(--muted);
  --color-muted-foreground:    var(--muted-foreground);
  --color-border:              var(--border);
  --color-input:               var(--input);
  --color-ring:                var(--ring);
  --color-chart-1:             var(--chart-1);
  --color-chart-2:             var(--chart-2);
  --color-chart-3:             var(--chart-3);
  --color-chart-4:             var(--chart-4);
  --color-chart-5:             var(--chart-5);

  /* Radius scale */
  --radius-sm:  calc(var(--radius) - 4px);
  --radius-md:  calc(var(--radius) - 2px);
  --radius-lg:  var(--radius);
  --radius-xl:  calc(var(--radius) + 4px);
}

@layer base {
  * {
    @apply border-border;
  }
  body {
    @apply bg-background text-foreground;
  }
}
```
