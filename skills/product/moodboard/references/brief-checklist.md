# Brief checklist

What a brief needs before searching, and where each item usually comes from. Fill from the prompt first, then the project files; ask the user only about what's left.

| Item | What it pins down | Usually found in | Good question if open |
|---|---|---|---|
| **Problem** | One screen or flow, and the job it does for the user. Not a topic. | Prompt | "Which moment is this: first-time sign-up, daily login, or recovering a locked account?" |
| **Target user** | Who uses it, how often, how expert, in what setting. | PRODUCT.md (users, audience) | "Who's logging in: finance admins at their desk, or employees approving on the go?" |
| **Platform** | Web desktop, responsive web, iOS, Android. Drives which sites and filters to use. | Prompt, codebase, PRODUCT.md | "Desktop web only, or does mobile matter for this screen?" |
| **Brand / theme / tone** | Personality words, existing colours and type, how serious or playful. | DESIGN.md (tokens, voice), PRODUCT.md (brand) | "Which is closer: Stripe-calm, Linear-sharp, or Monzo-friendly?" |
| **Constraints** | Light/dark, density, accessibility needs, components or decisions already fixed. | DESIGN.md, codebase, prompt | "Is SSO already decided, or is that part of what you're exploring?" |
| **Anti-references** | Looks or patterns to avoid, and why. | PRODUCT.md, prompt | "Anything you've seen that's exactly what you don't want?" |

## Specific enough

The brief is ready when you could look at a random screen and say whether it belongs, and why. Signs it isn't yet:

- The problem names a category ("onboarding", "dashboard") rather than a screen and a job.
- You'd search more than one unrelated screen type to cover it.
- Two equally plausible users would want opposite things.

Anti-references and some constraints can stay open; a sharp problem, user and platform can't.

## Brief write-back

Five or six lines, in this shape, for approval and for `brief.md`:

```
Problem:     Daily sign-in for a B2B treasury app; SSO-first, password as fallback.
User:        Finance leads at mid-size companies, desktop, several times a week.
Platform:    Web, desktop-first.
Tone:        Calm, precise, trustworthy; brand navy + one accent (DESIGN.md).
Constraints: Light theme, WCAG AA, uses existing shadcn form components.
Avoid:       Consumer-bank playfulness, illustration-heavy split screens.
```

`brief.md` also records the target count, the search plan table, and one dated line per follow-up search.
