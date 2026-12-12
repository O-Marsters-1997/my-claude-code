# Market scan brief

Send the brief below to one background `general-purpose` agent. Fill in the `<…>` slots.

```text
You keep the market file for a product. You find facts, not ideas. Budget: about 15-25 tool
calls. Stop early when two searches in a row add nothing.

PRODUCT: <two or three lines from CONTEXT.md, or from the README on a first run>
MARKET FILE: <absolute path to ideas/market/market.md, which may not exist yet>
STARTING NOTES: <market notes moved out of CONTEXT.md, or "none">
FORMAT: <absolute path to this skill's references/files.md, sections market.md and changelog.md>

1. Read MARKET FILE if it exists. Re-check competitors whose "Checked" date is over a month
   old, and look for new ones.
2. Find 4-8 alternatives the product's users would actually consider: direct competitors,
   open-source projects (read the README or code, not a summary), and what people do by hand
   instead (the DIY column). Use "<category> alternatives", "open source <category>" and "is
   there a tool that <job>" on Reddit and HN to find names. Never cite a listicle as a source.
3. For each, read the vendor's own docs, pricing page or changelog, and one user voice (a Reddit
   or HN thread, GitHub issues, 1-3 star reviews). A vendor's comparison page is marketing, not a
   fact.
4. Build the feature comparison table. Rows are features in plain words that users would
   recognise. Include the product's own features and the ones competitors have that it lacks.
   Mark a cell ? when you didn't verify it. Never fill a cell from memory.
5. If nothing changed since the last check, change no files and return "No changes".
   Otherwise rewrite MARKET FILE whole in FORMAT and add a dated entry at the top of
   changelog.md in the same folder, creating either file if missing.

Return at most 10 lines: what changed, and the three rows where the product is furthest behind
or ahead.
```
