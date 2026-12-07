# Templates

## Mechanism brief

The boundary between the source repo and everything after. No source technology: if a line names a
framework, library, file or function, rewrite it as the role that thing plays.

```markdown
# Mechanism brief: <feature> (from <repo>)

## In three sentences
<What it is, what drives it, what it hands off. Plain words.>

## Concepts
- **<Concept>**: <what it is, one line>

## Who decides what
- <Actor or component> decides <decision>, based on <input>.

## State and lifecycle
<Each stateful thing: its states and what moves it between them. A short list or arrow line.>

## Flows
1. **<Flow name>**: <trigger> → <steps> → <end state>

## Invariants
- <A rule that always holds, e.g. "code changes never happen in the main checkout">

## Left out
<Parts of the source feature not studied, and why.>
```

## Architecture card

One page, written once per target repo and reused.

```markdown
# Architecture card: <repo>

_Updated <date>, through ADR <latest number>._

## Glossary
- **<Term>**: <one line, from CONTEXT.md>

## Decisions
- ADR <n> <title>: <the decision in one line>

## Principles
- <one line each>

## Seams
- <Component>: owns <what>; entered through <where>
```

## Alignment note

One page. Component level only: no tables, endpoints or signatures.

```markdown
# Borrowing <feature> from <repo>

## What we're building
<Two or three sentences in the target's own terms.>

## How it differs from the source
- Keep: <...>
- Change: <...> because <...>
- Drop: <...> because <...>

## Concept map
| Source concept | Here | Status |
|---|---|---|
| <concept> | <target term or new name> | exists / new / dropped |

## Where each piece lives
- <New piece> → <owning component>

## Conflicts
- **<Conflict>** with ADR <n>. Options: <a>, <b>. Recommend <a> because <...>.

## Open questions
- <question>, or "None"

## Hand-off
<One ticket via /file-issue, or /to-prd. One line on why.>
```
