# Brief checklist

The brief needs these items before any search runs. Fill them from the prompt first, then from the project files. Ask the user only about what's still open.

| Item | What it pins down | Usually found in | Good question if open |
|---|---|---|---|
| Problem | One screen or flow and the job it does for the user. A topic doesn't count. | Prompt | "Which moment is this, first sign-up, daily login, or getting back into a locked account?" |
| Target user | Who uses it, how often, how expert they are, and where. | PRODUCT.md, under users or audience | "Who's logging in, finance admins at a desk or employees approving on their phone?" |
| Platform | Desktop web, responsive web, iOS or Android. This decides which sites and filters to use. | Prompt, codebase, PRODUCT.md | "Is this desktop web only, or does mobile matter for this screen?" |
| Brand, theme, tone | Personality words, existing colours and type, how serious or playful it is. | DESIGN.md for tokens and voice, PRODUCT.md for brand | "Which is closer, Stripe-calm, Linear-sharp or Monzo-friendly?" |
| Constraints | Light or dark, density, accessibility needs, components or decisions already fixed. | DESIGN.md, codebase, prompt | "Is SSO already decided, or is that part of what you're exploring?" |
| Anti-references | Looks or patterns to avoid, and why. | PRODUCT.md, prompt | "Have you seen anything that's exactly what you don't want?" |

## When it's specific enough

The brief is ready when you could look at any screen and say whether it belongs and why. It isn't ready yet if:

- the problem names a category like "onboarding" or "dashboard" instead of a screen and its job
- covering it would take searches for more than one unrelated screen type
- two equally likely users would want opposite things

Anti-references and some constraints can stay open. The problem, the user and the platform can't.

## Writing the brief back

Use five or six lines in this shape. The same text goes into `brief.md`.

```
Problem:     Daily sign-in for a B2B treasury app; SSO-first, password as fallback.
User:        Finance leads at mid-size companies, desktop, several times a week.
Platform:    Web, desktop-first.
Tone:        Calm, precise, trustworthy; brand navy + one accent (DESIGN.md).
Constraints: Light theme, WCAG AA, uses existing shadcn form components.
Avoid:       Consumer-bank playfulness, illustration-heavy split screens.
```

`brief.md` also holds the target count, the search plan table and one dated line for each follow-up search.
