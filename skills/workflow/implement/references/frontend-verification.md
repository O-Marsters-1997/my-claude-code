# Frontend verification

Run this before the review gate when the change touches a Solid component, route or `web/` code.
A green typecheck proves the types; only the running route shows reactivity defects, which Solid 2
reports as bracketed diagnostic codes at runtime.

1. `tsc` is clean.
2. `oxlint` with `eslint-plugin-solid` `v2-strict` is clean.
3. Vitest with the `@solidjs/diagnostics/vitest` matchers is green.
4. Start `just web-dev`, load each changed route through Playwright, and read the console. Any
   bracketed diagnostic code (`[STRICT_READ_UNTRACKED]` and so on) is a defect: fix it through its
   repair-guide anchor, never with `untrack()` or a lint disable.
5. Read the `/__solid/diagnostics` costs for the touched component.
6. Run `just design-shots` and check the route at 1440px and 390px against `DESIGN.md`.

Use the repo's own recipe names when they differ from `just web-dev` and `just design-shots`. The
repo's AGENTS.md or its plan states the definition of done; where it adds checks, run those too. If
a step cannot run, report which and why instead of marking the work verified.

Solid's own guidance for reading diagnostics is in
`node_modules/@solidjs/diagnostics/skills/agent-loops/SKILL.md`; follow it instead of restating it.
