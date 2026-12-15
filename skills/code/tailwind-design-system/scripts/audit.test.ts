import { test } from "node:test";
import assert from "node:assert/strict";
import { audit, contrast, parseTokens, resolveColor } from "./audit.ts";

const theme = `
@import "tailwindcss";
@theme {
  --color-*: initial;
  --color-canvas: oklch(1 0 0);
  --color-ink: oklch(0 0 0);
  --color-faint: oklch(0.9 0 0);
  --color-brand: oklch(0.55 0.17 258);
  --color-brand-on: oklch(0.6 0.17 258);
  --color-brand-soft: color-mix(in oklab, var(--color-brand), var(--color-canvas) 90%);
  --text-ui: 13.5px;
  --text-ui--line-height: 1.45;
  --spacing-gutter: 18px;
  --rail-w: 264px;
  --radius-pill: 9999px;
  @keyframes spin { to { rotate: 360deg; } }
}
`;

const button = `
import { tv } from "tailwind-variants";
export const button = tv({
  base: "h-8 text-ui rounded-pill",
  variants: { tone: { plain: "bg-canvas text-ink", quiet: "bg-canvas text-faint" } },
});
export const Card = (p) => <div class={\`p-\${p.pad} [&_.glyph::before]:size-3 px-[18px] w-[264px] text-[13.5px]\`} />;
export const Row = () => <div class="shadow-[0_0_0_1px_var(--color-border)] shadow-[0_0_0_1px_var(--color-border)] group-data-[open]/row:flex" />;
`;

const run = () => audit(theme, [{ path: "button.tsx", text: button }]);
const finding = (check: string) => run().findings.find((f) => f.check === check);

test("parses @theme tokens, skips nested blocks and records namespace locks", () => {
  const { tokens, locked } = parseTokens(theme);
  assert.deepEqual(locked, ["color"]);
  assert.ok(tokens.some((t) => t.name === "rail-w"));
  assert.ok(!tokens.some((t) => t.name.includes("rotate")));
});

test("resolves oklch, hex and color-mix through var references", () => {
  const vars = new Map(parseTokens(theme).tokens.map((t) => [t.name, t.value]));
  const white = resolveColor("#fff", vars)!;
  const black = resolveColor("var(--color-ink)", vars)!;
  assert.ok(Math.abs(contrast(black, white) - 21) < 0.05);
  const soft = resolveColor("var(--color-brand-soft)", vars)!;
  assert.ok(soft.L > 0.9 && soft.L < 1);
});

test("flags custom tokens tailwind-merge cannot classify when no config exists", () => {
  const f = finding("merge")!;
  assert.match(f.detail[1], /text-ui/);
  assert.match(f.detail[1], /rounded-pill/);
  const configured = audit(theme, [{ path: "tv.ts", text: button + `twMergeConfig: { extend: { theme: { text: ["ui"], radius: ["pill"] } } }` }]);
  assert.equal(configured.summary.unregisteredMergeTokens, 0);
});

test("checks contrast for co-occurring text/bg classes and -on pairs", () => {
  const detail = finding("contrast")!.detail.join("\n");
  assert.match(detail, /faint on canvas/);
  assert.match(detail, /brand-on on brand/);
  assert.doesNotMatch(detail, /ink on canvas/);
});

test("finds interpolated utilities, reaches, visual arbitrary values and repeats", () => {
  assert.equal(run().summary.dynamicClasses, 1);
  assert.equal(run().summary.reaches, 1);
  assert.match(finding("arbitrary-visual")!.detail.join("\n"), /2× shadow-\[0_0_0_1px_var\(--color-border\)\]/);
  assert.ok(!run().findings.some((f) => f.detail.join(" ").includes("group-data")));
});

test("matches literals to tokens only within a compatible namespace", () => {
  const detail = finding("literal-equals-token")!.detail.join("\n");
  assert.match(detail, /px-\[18px\] → --spacing-gutter/);
  assert.match(detail, /w-\[264px\] → --rail-w/);
  assert.match(detail, /text-\[13.5px\] → --text-ui/);
});

test("reports theme tokens outside namespaces and respects a locked palette", () => {
  assert.match(finding("no-utility")!.detail[1], /--rail-\*/);
  assert.equal(finding("palette"), undefined);
});
