# Writing the report

The report answers one question for someone who wasn't in the session: what in this repo doesn't
follow the skill, and how much of it is there? They should get the answer from the first screen
and only open a pattern when they want the lines.

`assets/report-template.html` is a finished report from a real run. Copy it, keep the `<style>`
block as it is, and replace the content. Don't invent new components or colours.

## Layout

In this order, and nothing else:

1. **Heading.** One plain sentence with the total: "go-app has 4 lines that break the Go skills".
   Use "follows go-errors" or "is up to date" when there is nothing to report.
2. **Lede.** Two or three sentences. What was checked (path, skills), how many patterns and files,
   and which pattern to fix first and why. Give an opinion. The reader wants to know where to
   start.
3. **Stats row.** Patterns, lines, missed lines, conflicts. Four numbers, no more.
4. **Conflicts.** Only when there are any, before the patterns (markup below).
5. **What doesn't conform.** Patterns grouped by theme (below).
6. **Problems with the skills.** Only when `references/origin.md` raised any rule. One card per
   rule: what was missed, by whom, the likely cause and its evidence.
7. **Issues I'd file.** A numbered list of proposed issue titles with their line counts, skills-repo
   issues last, then one line saying nothing is filed yet.
8. **Footer.** Mode, path, skills commit and repo, app commit, and the command to re-run.

## Grouping

A real audit can turn up forty patterns. Listed flat and sorted by count, the twenty naming nits
bury the two that lose errors. Group and rank them so the first screen holds what matters.

**Tier** each pattern by what happens if nobody fixes it:

| Tier | Test | Examples |
|---|---|---|
| Bug risk | The code can behave wrongly: a crash, a lost error, a race, a leak, a security hole. | `panic` on a runtime error, `%v` that breaks `errors.Is`, context stored on a shared struct |
| Consistency | It works, but differs from the rest of the codebase in a way that costs the next reader. | package layout, logger injection, error message shape |
| Style | Naming, wording, formatting. A linter could catch most of it. | `utils` package name, comment wording |

**Theme** each pattern by the section heading its rule sits under in the skill (`Errors`,
`Context`, `Handlers`). When several skills cover the same subject, their patterns share one
theme. Name themes in plain words; never use the skill's own file name as a theme.

Then lay them out:

- One `<h3>` per theme. Order themes by their worst tier, then by total lines.
- Inside a theme, patterns go bug risk first, then by count.
- Each pattern's summary shows its tier as a small label next to the count.
- Past twelve patterns, put every style-tier pattern into a single `<details>` at the end titled
  "Style, N patterns, M lines", each inside it as a plain list item with its links.
- The lede names at most three patterns to fix first, all bug risk if there are any.

Issues follow the same grouping. Up to eight patterns, propose one issue per pattern. Beyond that,
propose one issue per theme per package, except that a bug-risk pattern always gets an issue of
its own. Style patterns go into one issue per package.

## Origin

Each pattern's summary shows where its lines came from, from `references/origin.md`, as a short
plain note after the skills: "2 missed at the time" or "new rule". Inside the `<details>`, mark
each missed line with "missed" after its link, and "(agent)" when an agent wrote it. Lines of
unknown origin get no mark.

## Patterns, not findings

A pattern is one kind of non-conformance, described in plain words by what the code does wrong:
"Errors wrapped with `%v` or `%s`, so callers can't match them", not "wrap-with-w violation". The
count is the number of lines showing it.

- When two skills' rules ask for the same thing (go-errors and go-general both forbid `panic` on
  an error), they are one pattern listing both skills, and each line counts once.
- When one line breaks two different patterns, it appears under both.
- Rule slugs stay out of the page. They belong in issue bodies, where the next run matches them.

Inside each `<details>`, in this order: the rule quoted from the skill, one line starting `Fix:`
that says what to change, and the list of links. No per-line explanation or snippet: the link
shows the code. If one line needs a different fix from the rest, it doesn't belong to this
pattern; make it its own.

## Links

Link every line to GitHub at the commit audited, so the link still points at the right line after
the code moves:

```
https://github.com/<owner>/<repo>/blob/<full app HEAD sha>/<path>#L<line>
```

Take `<owner>/<repo>` from `git remote get-url origin` (strip `.git`, and turn
`git@github.com:o/r` into `o/r`). The link text is `path:line`. If the remote isn't GitHub or there
is none, write `path:line` as plain text and add one sentence to the footer saying why there are
no links.

## Problems with the skills

See the two `skillcard` blocks in the template.

## Conflicts

```html
<div class="conflict">
  <h3>go-http's new rule contradicts go-general</h3>
  <p>go-http now says:</p>
  <blockquote>Store the request's context on the handler struct ...</blockquote>
  <p>go-general says:</p>
  <blockquote>Never store a context in a struct field ...</blockquote>
  <p>Code can't follow both, so I haven't checked any for this rule. Issue 1 below asks the skills repo to pick one.</p>
</div>
```

## Writing

Load the `unslop` skill before writing the heading, lede, pattern names and fixes, if it is
installed. If not, hold to these:

- Plain words and short sentences. "Errors wrapped with `%v`", not "non-conformant error wrapping
  detected".
- Say what the code does and what to change. Skip how the audit worked.
- Active voice, sentence case, straight quotes, no em dashes, no emoji.
- None of: "finding", "violation", "non-conformance", "ensure", "leverage", "crucial",
  "robust". The reader is a developer deciding what to fix, not an auditor.
- No sign-off or offer of more help. The page ends at the footer.
