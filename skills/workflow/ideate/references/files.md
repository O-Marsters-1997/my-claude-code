# Files in `./ideas/`

Other skills read these by heading name. Keep the headings exactly as written here.

- `to-roadmap` boards `## Accepted` in `IDEAS.md`, and moves ticked report ideas there.
- `capture-idea` appends to `## Accepted` in `IDEAS.md`.

## CONTEXT.md

What grounds every run. No ideas, no market detail. Keep it under a page.

```markdown
# <Project>

## What it is
<Two or three lines: what it does and the bet it makes.>

## Who it's for
<Who uses it and what they use it for.>

## Constraints
- <What it must never become, and limits from the stack, licence or the user's habits.>

## Assumptions
- A1: <assumption> (basis: code | user | guess)
```

Number assumptions in order and never renumber them. When the user corrects one, rewrite it in
place with basis `user`.

## IDEAS.md

Every idea from every source, one line each. Lines move between sections verbatim, because other
skills match on the text.

```markdown
# Ideas

## Accepted

## Proposed

## Shipped

## Rejected
```

Line form: `- [YYYY-MM-DD] Title — one-sentence summary`. The date is when the idea first
appeared, which also names the report it came from. Rejected lines add the reason at the end:
`(rejected: <reason>)`.

## market/market.md

Rewritten whole when the market changes. Read it like the comparison table on a SaaS pricing page.

```markdown
# Market

_Checked YYYY-MM-DD_

## Feature comparison

| Feature | <This product> | <Competitor A> | <Competitor B> | DIY |
|---|---|---|---|---|
| <feature in plain words> | ✓ | ✓ | ✗ | Partial |

✓ has it · ✗ doesn't · Partial · ? not checked

## Competitors

### <Name> (<url>)
<Two to four lines: who it's for, what it does well, where it falls short. Every claim links its
source.>
```

## market/changelog.md

Newest first. One entry per run that changed `market.md`.

```markdown
# Market changelog

## YYYY-MM-DD
- Added <competitor>: <one line>.
- <Competitor> now has <feature> (<url>).
```

## Migration

A `CONTEXT.md` may hold idea lists, market notes or other sections. Before the run, split it:

1. Move idea lines verbatim into `IDEAS.md`. `Accepted ideas` goes to `## Accepted`,
   `Proposed ideas (pending)` to `## Proposed`, `Implemented ideas` to `## Shipped` and
   `Rejected ideas (with reason)` to `## Rejected`.
2. Hand any market section to the market scan as its starting point. Its first `market.md` and
   changelog entry replace it.
3. Fold positioning into `## What it is` and keep any assumptions. Drop capability inventories,
   job maps and insight lists.
4. Say in the chat reply that you split the file, in one line.
