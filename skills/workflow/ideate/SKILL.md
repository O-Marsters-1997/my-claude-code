---
name: ideate
description: >
  Use whenever the user asks what to build next in this project: "what should I build next?",
  "any ideas for this project?", "what's missing?", "where could this go?", "what are competitors
  doing?", "how do I grow this?". Trigger for roadmap ideation, product discovery and competitive
  comparison in a codebase, even when the user never says "ideate". Reads the code and the market,
  then writes 15-20 feature ideas of any size to an HTML report where the user ticks the ones to
  put on the roadmap. For "which skill should I run next?" use artifact-scan.
---

# Ideate

Give the user a batch of 15-20 feature ideas for this codebase, in one consistent format, in an
HTML report they can read in two minutes. The user decides what is feasible. Your job is range
and clarity, so nothing gets cut for being too big, too small or unproven.

Everything lives in `./ideas/`. The formats are in `references/files.md`.

| File | Holds |
|---|---|
| `CONTEXT.md` | what the project is, who it's for, its constraints, the assumptions log |
| `IDEAS.md` | every idea, under Accepted, Proposed, Shipped and Rejected |
| `market/market.md` | feature comparison table against competitors, plus a note per competitor |
| `market/changelog.md` | dated list of what changed in the market file |
| `reports/YYYY-MM-DD-ideate.html` | one run's ideas, with checkboxes |

## 1. Load context

Start the market scan first (step 2) so it runs while you read.

- Read `./ideas/CONTEXT.md` and `./ideas/IDEAS.md` if they exist. If `./ideas/CONTEXT.md` holds
  idea lists or market notes, move them out first (see Migration in `references/files.md`).
- Read the repo: the README, product and design docs, ADRs, the entry points, the main user
  flows, recent `git log`. Note signals as you go, such as half-built features, TODOs, flows that
  dead-end, settings with no UI and errors the user can't act on. Signals become evidence for
  ideas, so keep the `file:line`, commit or doc section.
- Read the user's own usage history only when the prompt asks for it (Claude transcripts under
  `~/.claude/projects/`, shell history, installed tools). It matters for personal tools, and for
  most products it's noise. Treat it as a tiebreaker and a source of evidence, not the main source
  of ideas: it is the easiest evidence to quote, so left alone it crowds out the market and bets.
- If an Accepted idea shows up as built in `git log` or the code, move its line to Shipped.

**First run only.** When `./ideas/CONTEXT.md` doesn't exist, ask up to 3 questions with
`AskUserQuestion` about what only the user knows: who uses it, what it must never become, what
they've tried and dropped. Write the answers into `CONTEXT.md`. On later runs ask nothing. Log
anything you had to guess, including questions the user had no answer to, in the assumptions log,
where the user can correct it.

## 2. Market scan

Spawn one background `general-purpose` agent with the brief in `references/market-scan.md`. It
owns all web access, rewrites `market/market.md` when something changed and appends to
`market/changelog.md`. Read the repo while it runs, and generate only after its completion
notification arrives. If it fails, say so in one line and carry on.

The code outranks the web for this product's own column. When a cell says this product lacks
something the code has, fix the cell and add a changelog line saying so.

## 3. Generate

Write the ideas yourself, in one pass, so the user sees them in minutes.

- **Every idea is a feature a user would notice:** a screen, a flow, a capability, an
  integration. Bugs and internal tweaks don't belong here. Mention any you found in the chat reply
  so the user can file them with `/file-issue`.
- **Any size.** A one-day change and a quarter-long bet sit side by side. Don't sort by size or
  tag it.
- **Build on the system, don't stop at it.** Extending what exists is good. Some ideas should
  also take the product somewhere it doesn't go yet: what the market has and this lacks, what a
  signal suggests users want, what nobody offers. Stay inside the constraints in `CONTEXT.md`.
- **Mix the sources.** When usage history was read, at most about a third of the ideas rest mainly
  on it, and at least a third come from the market table or are bets (for 15 ideas: at most 5 and
  at least 5). Tally each idea's main evidence source before writing the report. If either bound
  fails, replace ideas from the over-full source until both hold.
- **Skip only repeats.** Drop an idea that is already in any section of `IDEAS.md`, under any
  name, or already built (check the code). Everything else ships.
- **A focus re-weights.** With `/ideate <focus>`, most ideas sit in the focus area, and at least
  2 sit outside it.

Group the ideas into 3-5 themes named in the product's own words. Number them 1 to N across the
whole report. Each idea has exactly four parts:

1. **Title.** What the user gets, in plain words ("A logs page with live tail"). No jargon, no
   internal names.
2. **Problem.** Who hits what today, in one or two sentences.
3. **Solution.** What the feature does and how that removes the problem, in one to three
   sentences.
4. **Evidence.** 1-4 bullets, each a signal from the repo (`file:line`, a commit, a doc
   section), a market row ("Orca: ✓, us: ✗") with its source, a usage-history line, or a line from
   `CONTEXT.md`. Ideas
   with no evidence still ship, with the bullet "No direct evidence, a bet."

Each idea also gets a one-line summary for `IDEAS.md` and the roadmap: one sentence that says what
the user gets and makes sense on its own. Write it fresh rather than cutting the first sentence
of the Solution.

## 4. Write

1. Write the report from `references/report-template.html` to
   `./ideas/reports/YYYY-MM-DD-ideate.html` (add `-2`, `-3` if the name is taken). Repeat the
   `section` per theme and the `article` per idea, HTML-escape the text, and leave the script as
   it is. Its copy button builds the `/to-roadmap` prompt from each ticked card's `data-line`.
2. Append every idea to `## Proposed` in `IDEAS.md`, one line each, in the form the report's
   checkbox copies.
3. Update the assumptions log in `CONTEXT.md`.
4. Reply in chat with at most 5 lines: the report path, the number of ideas per theme, any bugs
   you spotted, anything the user should check (guessed assumptions, a split `CONTEXT.md`, a
   market cell you corrected), and "Tick the ideas you want and press Copy prompt." Don't restate
   the ideas.

**More.** On "more", "more like 4" or "more on <theme>", generate another batch the same way,
append it to the same report as new theme sections with the numbering continued, and add it to
Proposed.

When finished, ask: 'Would you like to log feedback? (yes/no)'. If yes, invoke
skill-feedback-collector passing this skill's name and path.
