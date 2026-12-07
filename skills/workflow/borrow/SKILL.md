---
name: borrow
description: >
  Studies one feature of someone else's open source repo, works out how it is built, and fits the
  idea into this repo's architecture as work the usual pipeline can take. Borrows the idea, never
  clones the code. Use when the user says "borrow X from <repo>", "how does <repo> do X and could we
  have it", "study this feature in <github url>", "steal the idea of X from Y", or points at an
  outside repo's feature and asks how it would fit here. Ends in a /file-issue ticket or a /to-prd
  run. Not for adding a dependency, vendoring code, or reviewing this repo's own code.
---

# Borrow

```
Source repo ─► 1 Locate ─► 2 Understand ─► mechanism brief
                                                │ (source repo not opened again)
              user's spec + architecture card ─► 3 Align (+ /grilling if needed)
                                                │
                                   alignment note ─► user approves
                                                │
                    4 Hand off: small ─► /file-issue ─► /implement
                                large ─► /to-prd ─► usual pipeline
```

Tokens are the budget. The source repo is read in stages 1 and 2 only. After that the **mechanism
brief** stands in for it, so the brief has to carry everything stage 3 needs, invariants above all.

Ask at the start, in one message, for anything missing: the repo URL, the feature, and the user's
spec (what to keep, change or drop). A spec of "not sure yet" is fine; stage 3 asks again. If the
user already has a mechanism brief, start at stage 3.

## 1. Locate

Clone into the session scratchpad, never inside the target repo. File list only, no contents:

```bash
git clone --depth 1 --filter=blob:none --no-checkout <url> <scratch>/<repo>
cd <scratch>/<repo>
git ls-tree -r --name-only HEAD | grep -i <feature> | xargs -n1 dirname | sort | uniq -c | sort -rn | head -20
git ls-tree -r --name-only HEAD | grep -iE '^docs/.*<feature>'
```

Try synonyms if the feature's name in the source differs from the user's. Pick the **core**
folder(s): where the logic lives, not tests, fixtures, UI chrome or generated files. Read the
feature's user docs now (`git show HEAD:<path>`); they say *what* the feature does.

## 2. Understand

Check out only the core slice:

```bash
git sparse-checkout set --no-cone '/<core>/' '!*test*' '!**/fixtures/'
git checkout
find . -type f -not -path './.git/*' | wc -l
```

**Size guard.** Never index a whole outside repo with codegraph: not `init`, not `index`, not the
MCP server pointed at it. Indexing all of one 42k-file repo used up the laptop's memory and forced
a hard restart. Count the checked-out files first. Under about 1k, go on. Over that, narrow the
sparse set; if it can't get under 1k without losing the core, stop and ask the user. Memory does
not scale with the slice alone (codegraph still walks git's full path list), so the cap is not a
formality.

```bash
codegraph init -y .
grep -rh '^export' <spine files> | head -50   # names to query
codegraph node <symbol>
codegraph callers <symbol>
codegraph explore "<SymbolA SymbolB SymbolC>"
```

Query exported names from the spine files. Natural-language `explore` questions come back
scattered on a slice; symbol names don't. Docs say what; code says how. Stop reading when every
section of the brief can be filled.

Write the **mechanism brief** to `<scratch>/<repo>-<feature>-brief.md` using
[references/templates.md](references/templates.md). No source technology in it: no framework,
library, file or function names. A reader should be able to build the mechanism in any stack from
the brief alone. Then delete the clone (`rm -rf <scratch>/<repo>`); it is not needed again.

## 3. Align

Inputs: the brief, the user's spec, and the target repo's **architecture card**.

**The card.** One page, reused across every borrow: the `CONTEXT.md` glossary terms, one line per
ADR (`docs/adr/*`), and the design principles (from `CLAUDE.md`, `AGENTS.md` or the README). Look
for it at `docs/architecture-card.md`. If missing, build it, show it, and ask where it should live
before saving; that path is the default. If present, reuse it and only add ADRs newer than it.
Template in [references/templates.md](references/templates.md).

Then:

1. **Concept map.** For each concept in the brief: exists here (name the target's term), new, or
   dropped (with the spec's reason).
2. **Owners.** For each new piece, which part of the target owns it.
3. **Flows against ADRs.** Walk every flow and invariant from the brief past the card. Each
   conflict becomes a choice with options and a recommendation.
4. **Confirm seams.** A few `codegraph explore "<target symbols>"` lookups on the target (its own
   index is fine) to check the seams look the way the card says. Fix the card if they don't.
5. If open questions or conflicts are still undecided, run `/grilling` on just those. Skip it when
   nothing is open.

Write the **alignment note** (template in references) to `docs/borrow/<feature>.md` in the target
repo. Stop at component level: once it names tables, endpoints or signatures it has slid into
stage 4's job. Show it and get the user's approval before handing off.

## 4. Hand off

- **Fits one ticket** (one component touched, no open journey questions): `/file-issue`, with the
  note linked in Context, then `/implement`.
- **Larger**: `/to-prd`, passing the alignment note as its prior. It reads approach-style docs and
  skips questions they settle.

Say which and why in one line; the user starts it.

## Worked example

[references/orca-bots.md](references/orca-bots.md): stages 1 and 2 on `stablyai/orca`'s bots
feature, with the numbers and the brief it produced.

When finished, ask: 'Would you like to log feedback? (yes/no)'. If yes, invoke
skill-feedback-collector passing this skill's name and path.
