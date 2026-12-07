---
name: borrow
description: >
  Studies one feature of someone else's open source repo, works out how it is built, and fits the
  idea into this repo's architecture as work the usual pipeline can take. No code is copied. Use
  when the user says "borrow X from <repo>", "how does <repo> do X and could we have it", "study
  this feature in <github url>", "steal the idea of X from Y", or points at an outside repo's
  feature and asks how it would fit here. Ends in a /file-issue ticket or a /to-prd run. Not for
  adding a dependency, vendoring code, or reviewing this repo's own code.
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

Spend as few tokens as possible. Read the source repo in stages 1 and 2 and nowhere else. From
stage 3 on, the mechanism brief stands in for the source, so it has to hold everything stage 3
needs, the invariants most of all.

Start by asking, in one message, for whatever is missing: the repo URL, the feature, and the
user's spec (what to keep, change or drop). "Not sure yet" is an acceptable spec, and stage 3 asks
again. If the user already has a mechanism brief, go straight to stage 3.

## 1. Locate

Clone into the session scratchpad, outside the target repo. Fetch the file list and no file
contents:

```bash
git clone --depth 1 --filter=blob:none --no-checkout <url> <scratch>/<repo>
cd <scratch>/<repo>
git ls-tree -r --name-only HEAD | grep -i <feature> | xargs -n1 dirname | sort | uniq -c | sort -rn | head -20
git ls-tree -r --name-only HEAD | grep -iE '^docs/.*<feature>'
```

The source may call the feature something other than the user does, so try synonyms. Pick the core
folders, the ones that hold the logic. Leave out tests, fixtures, UI and generated files. Read the
feature's user docs now with `git show HEAD:<path>`, to learn what the feature does before reading
how.

## 2. Understand

Check out only the core folders:

```bash
git sparse-checkout set --no-cone '/<core>/' '!*test*' '!**/fixtures/'
git checkout
find . -type f -not -path './.git/*' | wc -l
```

Never index a whole outside repo with codegraph, whether by `init`, by `index`, or by pointing the
MCP server at it. On a large repo that can use up the machine's memory and force a hard restart.
Count the checked-out files first. Under about 1k, carry on. Over that, narrow the sparse set, and
if the core can't fit under 1k, stop and ask the user. A small slice still costs more memory than
its size suggests, because codegraph walks git's full path list and skips the missing files.

```bash
codegraph init -y .
grep -rh '^export' <spine files> | head -50   # names to query
codegraph node <symbol>
codegraph callers <symbol>
codegraph explore "<SymbolA SymbolB SymbolC>"
```

Query the exported names from the spine files. On a slice, natural-language `explore` questions
return scattered results, and symbol names return focused ones. Stop reading once every section of
the brief can be filled.

Write the mechanism brief to `<scratch>/<repo>-<feature>-brief.md` from the template in
[references/templates.md](references/templates.md). Keep source technology out of it: no
framework, library, file or function names. Someone working in any stack should be able to build
the mechanism from the brief alone. Then delete the clone with `rm -rf <scratch>/<repo>`.

## 3. Align

The inputs are the brief, the user's spec, and the target repo's architecture card.

The card is one page, reused for every borrow. It holds the `CONTEXT.md` glossary, one line per ADR
in `docs/adr/`, and the design principles from `CLAUDE.md`, `AGENTS.md` or the README. Look for it
at `docs/architecture-card.md`. If it exists, reuse it and add only ADRs newer than it. If it
doesn't, build it from the template, show it to the user, and ask where to save it, offering that
path as the default.

Then:

1. Map each concept in the brief: it already exists here (give the target's term), it is new, or it
   is dropped (give the reason from the spec).
2. Name the part of the target that owns each new piece.
3. Walk every flow and invariant in the brief past the card. Turn each conflict with an ADR into a
   choice, with options and a recommendation.
4. Run a few `codegraph explore "<target symbols>"` lookups on the target, using its own index, to
   check its seams match the card. Correct the card if they don't.
5. If any questions or conflicts are still undecided, run `/grilling` on those alone. If nothing is
   open, skip it.

Write the alignment note to `docs/borrow/<feature>.md` in the target repo, from the template. Keep
it at component level. A note that names tables, endpoints or signatures has started doing stage
4's work. Show it to the user and wait for approval before handing off.

## 4. Hand off

If the work fits in one ticket (it touches one component and leaves no journey questions open), run
`/file-issue` with the note linked under Context, then `/implement`. If it is bigger, run `/to-prd`
and pass the alignment note as its prior, so it skips the questions the note already settles.

Tell the user which route and why in one line, and let them start it.

When finished, ask: 'Would you like to log feedback? (yes/no)'. If yes, invoke
skill-feedback-collector passing this skill's name and path.
