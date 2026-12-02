# Why a line doesn't conform

The baseline assumes the code conformed when it was last audited, and a skill change is what
moved it out. Often that's false. Code merged between audits, agents that never loaded the skill,
and rules buried where nobody reads them all leave lines that were wrong from the day they were
written. Those lines point at a problem with the skill, not the code, and fixing the code alone
lets the next batch through the same gap.

So for every line in the report, work out which of these it is:

| Origin | Meaning | What it says |
|---|---|---|
| **new rule** | The rule arrived or changed after the line was written. | Expected drift. Fix the code. |
| **missed** | The rule was already in the skill when the line was written. | Fix the code, and ask why the skill didn't take. |
| **unknown** | Blame or the rule's history can't be read (rewritten history, a vendored file, a squashed import). | Fix the code. Say nothing more. |

## Tracing it

When the rule entered the skills repo. Search for a distinctive phrase from the rule's text, not
its heading, since headings get reworded:

```bash
git -C "$root" log --reverse --format='%h %aI %s' -S '<phrase>' -- "$rel" | head -1
```

For a changed rule, use the commit that made the change. In diff mode that is inside
`from..to`, so every pre-existing line hit by it is **new rule** by definition.

When the line was written, and by whom:

```bash
git blame -L <line>,<line> --porcelain <path>    # commit sha and author-time
git log -1 --format='%aI%n%B' <sha>              # date and message, for trailers
```

The line is **missed** when its author date is after the rule's commit date. One blame per line
is cheap; for a pattern with dozens of lines, blame a sample of ten and say so.

## Who wrote it

A missed line written by an agent is the strongest signal, because the skill exists precisely so
the agent follows the rule. Treat a commit as agent-written when its message has a
`Co-Authored-By:` trailer naming Claude or another model, a `Generated with` line, or the
author is a known bot account. Everything else counts as human-written.

## Problems with the skills

Group the missed lines by rule. A rule is worth raising when two or more agent-written lines
missed it, or when it was missed in more than half the lines that show it. For each one, look at
the skill as it stood when the code was written (`git show <rule-commit>:<rel>/...`) and say
which of these fits best:

- **Not loaded.** The skill's `description` doesn't mention the file type or task the code came
  from, so an agent writing that code had no reason to load it.
- **Buried.** The rule sits in a `references/` file that `SKILL.md` only points at for some other
  task, so the agent never read it.
- **Unclear.** The rule is worded so that the code arguably follows it, or an example in the skill
  shows the very thing the rule forbids.
- **Outvoted.** A sibling skill, or a more specific one, says something that pulls the other way.

Give the evidence (the description text, where the rule lives, the conflicting line) rather than a
guess. If none fits, say the cause is unclear. Rules from one skill with the same cause share one
card and one proposed issue against the skills repo, under the same approval rule as every other
issue.

Don't do this for a rule with no missed lines. It worked, or it's new.
