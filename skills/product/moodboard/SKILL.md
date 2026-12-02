---
name: moodboard
description: >
  Builds a UI inspiration moodboard for one specific UI problem. Sharpens a brief, searches
  free galleries such as Dribbble, 21st.dev, Behance and Land-book, searches the open web for
  case studies and roundups, keeps about twelve screens with a reason for each, and saves one
  HTML page of horizontal galleries. Use when the user says "moodboard", "moodboard the login
  page for my fintech app", "design inspiration for X", "show me examples of X screens", "how
  do other apps do X" or "what do good X pages look like", or is unsure how a screen should
  look and wants references before building it. Not for building or restyling the UI. Hand
  that to impeccable.
---

# Moodboard

The user is a developer, not a designer. They want a moodboard when they don't know how to solve a UI problem and want to point at real screens and say "I like the hierarchy from A and the empty state from B". The board starts that conversation. It is never a finished design. Twelve screens that each earn a reason are worth more than sixty that only match a keyword.

Every board answers one specific problem. "Dashboard analytics" is a topic. "The overview screen a B2B finance lead opens every morning to check cash runway, on desktop, dark, dense" is a problem. Most of the board's value comes from the work done before the first search.

## Workflow

Every brief goes through the same eight steps.

### 1. Load context

Read the prompt. Then run impeccable's launcher from the user's project directory:

```
<impeccable-skill-dir>/scripts/impeccable context
```

It loads PRODUCT.md and DESIGN.md. If the launcher fails, read those files yourself. If they don't exist, tell the user once that `impeccable init` would record product context for next time, and carry on without it.

Open [references/brief-checklist.md](references/brief-checklist.md) and mark each item answered, inferred or open.

### 2. Sharpen the brief

Ask about the open items only, one question at a time with `AskUserQuestion`, the way the `grilling` skill does it. Each question gets three concrete options with your pick first and marked `(Recommended)`, plus "Chat about this". One answer often makes the next question pointless, so never batch them. Don't ask about anything the prompt or the project files already answer, and look facts up yourself.

The checklist guides the questions. It doesn't block the search. Stop asking once you could look at a screen and say whether it fits. A missing anti-reference is fine if the rest is sharp.

Write the brief back in five or six lines and ask the user to approve it. Revise it until they do.

### 3. Plan the searches

Read [references/sources.md](references/sources.md). Pick the 3 to 5 sites that suit the platform and problem. Free sites come first, and paid ones only count if the user has an account. Add two or three open web searches for the problem itself, because roundups, case studies, pattern articles and real products often beat any gallery. The site list in sources.md is where you start, and you can go beyond it.

Write the plan as a table before running anything:

| Source | Search terms | Platform filter | Limit |
|---|---|---|---|
| Web search | "B2B SaaS login page examples", "SSO login UX case study" | n/a | 10 |
| Dribbble | "fintech login" | n/a | 8 |
| 21st.dev | "sign in" | n/a | 6 |

Use plain phrases that a site's own search understands, usually the screen type plus one or two words. Words from the brief like "trustworthy" or "calm" find nothing, so save them for curation. Show the user the table and go ahead unless they object.

### 4. Gather

Collect about three times the target. The target is 12 unless the user asks for another number, so aim for around 36 candidates. Record the title, the creator or product, the site, the source URL and an image for each one.

Use the Chrome browser through the `claude-in-chrome` tools for any site that blocks plain fetching. This user always has it, so every card gets an image. If the browser tools won't connect, stop and tell the user. An imageless board isn't worth shipping.

Download each image with `curl` into `moodboards/<slug>/img/`, named `<site>-<n>.<ext>`. Sites that block hotlinking then can't break the board, and it opens offline. sources.md says how to reach each site and where to find its image.

### 5. Curate

Read [references/curation-rubric.md](references/curation-rubric.md). Score every candidate against the brief. Drop anything that clashes with the product's purpose, theme, user or anti-references, and keep the target number. Each keeper gets one line that ties it to a specific part of the brief. Keep the set varied, since a board where every screen solves the problem the same way leaves the user nothing to choose between.

### 6. Group

Sort the keepers into 2 to 4 sections. Group by design direction, such as "Quiet and editorial" and "Dense and data-forward", or by concern, such as "The form", "SSO and errors" and "Empty and loading". Give sections names the user can refer back to, as in "more like section 2". A small board, or one whose direction is already decided, can have a single section.

### 7. Present

Fill in [assets/board.html](assets/board.html) and save it to the user's project:

```
moodboards/<slug>/
├── index.html   # the board
├── brief.md     # the approved brief and the search plan behind it
└── img/         # downloaded screenshots
```

Make `<slug>` a short kebab-case name for the problem, such as `b2b-fintech-login`. Copy the template and replace only the JSON inside `<script id="board">`. It holds the title, the brief lines and the sections. Each item has `image`, `url`, `credit`, `site`, `kind` and `reason`, where `kind` is `shipped` or `concept`. The page renders from that JSON, so later rounds only edit the JSON.

Each card shows the image, a credit that links to the source page, the site and the reason. Cards are numbered across the whole board so the user can say "number 7". Open the board with `open moodboards/<slug>/index.html`, sum up the sections in a few lines, and offer in one line to publish it as a private artifact.

### 8. Iterate

Requests like "more like the third one", "add a section on mobile" or "only dark themes" go back to step 3 with a narrower plan, shaped by what the user liked. In a new session, read `brief.md` first. Add to the same board by appending cards to a section or adding a new one, and log the follow-up search in `brief.md`. Leave the cards the user has already seen where they are.

## Handing off

Once the user knows what they want, for example "the layout from 2 and the colours from 5", the moodboard is done. Offer to pass the brief and the chosen references to `impeccable` to design or build the screen. Don't build it here.
