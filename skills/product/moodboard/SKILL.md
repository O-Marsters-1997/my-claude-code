---
name: moodboard
description: >
  Builds a curated UI design-inspiration moodboard for one specific UI problem: sharpens a
  brief, searches free inspiration sites (Dribbble, 21st.dev, Behance, Awwwards, Land-book and
  others) and the open web for case studies and roundups, keeps the best dozen screens with a reason for each, and saves a single HTML
  board of horizontal galleries. Use when the user says "moodboard", "moodboard the login page
  for my fintech app", "design inspiration for X", "show me examples of X screens", "how do
  other apps do X", "what do good X pages look like", or is unsure how a screen should look
  and wants references before building it. Not for building or restyling the UI itself; hand
  that to impeccable.
---

# Moodboard

The user is a developer, not a designer. They reach for a moodboard when they don't know how to solve a UI problem and want to point at real screens: "I like the hierarchy from A and the empty state from B". The board is a starting point for that conversation, never a finished design. Twelve well-chosen screens, each with a reason, beat sixty that only match a keyword.

Every board answers **one specific problem**. "Dashboard analytics" is a topic; "the overview screen a B2B finance lead opens every morning to see cash runway, desktop, dark, dense" is a problem. The work before the search is what makes the board useful.

## Workflow

Run the same eight steps for every brief.

### 1. Load context

Read the prompt, then load project context with impeccable's launcher, from the user's project directory:

```
<impeccable-skill-dir>/scripts/impeccable context
```

It loads PRODUCT.md and DESIGN.md. If they don't exist, or the launcher fails, read those files directly if present; if missing, say once that `impeccable init` would capture product context for next time, then carry on. Never block on it.

Open [references/brief-checklist.md](references/brief-checklist.md) and mark each item answered, inferred, or open.

### 2. Sharpen the brief

Grill only on the open items, one question at a time with `AskUserQuestion`, in the style of the `grilling` skill: three concrete options with your recommendation first and marked `(Recommended)`, plus "Chat about this". Each answer can make the next question unnecessary, which is why they go one at a time. Never ask for something the prompt or the project files already settle, and never ask a fact you could look up.

The checklist steers, it doesn't gate. Stop when the problem is specific enough that you could tell a good reference from a bad one; a missing anti-reference is fine if everything else is sharp.

Then write the brief back in five or six lines and ask for approval. Edit until approved.

### 3. Plan the searches

Read [references/sources.md](references/sources.md). Pick the 3–5 sites that fit the platform and problem, free ones first (paid sites only if the user has an account), and always add two or three open web searches for the problem itself: roundups, case studies, pattern articles and real products often hold better examples than any gallery, and sources.md's list is a starting point, not a boundary. Write the plan before running anything:

| Source | Search terms | Platform filter | Limit |
|---|---|---|---|
| Web search | "B2B SaaS login page examples", "SSO login UX case study" | n/a | 10 |
| Dribbble | "fintech login" | n/a | 8 |
| 21st.dev | "sign in" | n/a | 6 |

Search terms are plain phrases a site's own search understands: the screen type and one or two qualifiers. Brief jargon ("trustworthy", "calm") finds nothing; put it in curation instead. Show the plan to the user in one short table and go unless they object.

### 4. Gather

Collect about **three times the target** (target defaults to 12, so ~36 candidates). For each candidate record: title, creator or product, site, source URL, and an image.

Use the Chrome browser (the `claude-in-chrome` tools) for every site that blocks plain fetching; it is always available for this user, so don't fall back to link-only cards. If the browser tools fail to connect, stop and tell the user rather than shipping an imageless board. See sources.md for how each site is reached and how to get its image.

Save images into `moodboards/<slug>/img/` with `curl`, named `<site>-<n>.<ext>`, so the board survives hotlink blocking and works offline.

### 5. Curate

Read [references/curation-rubric.md](references/curation-rubric.md). Score every candidate against the brief, drop anything that clashes with the product's purpose, theme, user or anti-references, and keep the target number. Each keeper gets one line tying it to a specific part of the brief. Diversity matters: a board where every screen solves the problem the same way has nothing to choose between.

### 6. Group

Sort keepers into 2–4 sections, by design direction ("Quiet and editorial" / "Dense and data-forward") or by concern ("The form" / "SSO and errors" / "Empty and loading"). Name sections so the user can say "more like section 2". One section is fine when the board is small or the direction is already decided.

### 7. Present

Fill [assets/board.html](assets/board.html) and save the board to the user's project:

```
moodboards/<slug>/
├── index.html   # the board
├── brief.md     # the approved brief, plus the search plan that produced it
└── img/         # downloaded screenshots
```

`<slug>` is short kebab-case from the problem, e.g. `b2b-fintech-login`. Copy the template and replace only the JSON inside `<script id="board">`: the title, the brief lines, and the sections with their items (`image`, `url`, `credit`, `site`, `kind` as `shipped` or `concept`, `reason`). The page renders from that JSON, so later iterations only edit the JSON. Every card shows the image, a credit linked to the source page, the site, and the reason, numbered across the board so the user can say "number 7". Open the board (`open moodboards/<slug>/index.html`), summarise the sections in a few lines, then offer in one line to publish it as a private artifact.

### 8. Iterate

Requests for more ("more like the third one", "add a section on mobile", "only dark themes") go back to step 3 with a narrower plan, informed by what the user liked. Read `brief.md` first if this is a new session. Add to the same board: append cards to an existing section or add a section, and record the follow-up search in `brief.md`. Don't silently reshuffle what the user has already seen.

## Handing off

When the user knows what they want ("the layout from 2, the colours from 5"), the moodboard has done its job. Offer to hand the brief and the chosen references to `impeccable` to design or build the screen; don't build it here.
