#!/usr/bin/env node
import { readFileSync, readdirSync, statSync } from "node:fs";
import { join, relative, resolve } from "node:path";

export type Token = { name: string; value: string; block: "theme" | "theme-inline" | "root" };
export type Finding = { check: string; severity: number; title: string; detail: string[] };
type Oklab = { L: number; a: number; b: number; alpha: number };

const NAMESPACES = [
  "color", "font", "text", "font-weight", "tracking", "leading", "breakpoint", "container",
  "spacing", "radius", "shadow", "inset-shadow", "drop-shadow", "text-shadow", "blur",
  "perspective", "aspect", "ease", "animate",
].sort((a, b) => b.length - a.length);

const TSHIRT = /^(\d+(\.\d+)?)?(xs|sm|md|lg|xl)$/;
const MERGE_KNOWN: Record<string, (key: string) => boolean> = {
  text: (k) => TSHIRT.test(k) || k === "base",
  shadow: (k) => TSHIRT.test(k),
  "inset-shadow": (k) => TSHIRT.test(k),
  "drop-shadow": (k) => TSHIRT.test(k),
  radius: (k) => TSHIRT.test(k),
  blur: (k) => TSHIRT.test(k),
  "font-weight": (k) => ["thin", "extralight", "light", "normal", "medium", "semibold", "bold", "extrabold", "black"].includes(k),
  tracking: (k) => ["tighter", "tight", "normal", "wide", "wider", "widest"].includes(k),
  leading: (k) => ["none", "tight", "snug", "normal", "relaxed", "loose"].includes(k),
};
const UTILITY_PREFIX: Record<string, string> = { radius: "rounded", "font-weight": "font" };
const VISUAL = /^(text|bg|border(-[trblxyse])?|ring|outline|shadow|inset-shadow|drop-shadow|fill|stroke|from|via|to|decoration|rounded(-[a-z]+)?|font|tracking|leading|duration|ease|opacity|accent|caret|placeholder|divide)$/;
const PALETTE = /\b(?:bg|text|border|ring|fill|stroke|from|via|to|outline|decoration|shadow|accent|caret|divide|placeholder)-(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-(?:50|[1-9]00|950)\b/g;
const UTILITY_PREFIXES = "bg|text|border|ring|outline|fill|stroke|from|via|to|shadow|rounded|font|leading|tracking|p[xytrbl]?|m[xytrbl]?|gap(?:-[xy])?|w|h|size|min-[wh]|max-[wh]|grid-cols|grid-rows|col-span|row-span|inset|top|right|bottom|left|z|opacity|translate-[xy]|basis";
const DYNAMIC = new RegExp(`[\\s"'\`:](?:${UTILITY_PREFIXES})-\\$\\{`, "g");
const NAMESPACE_FOR: [RegExp, (ns: string | null) => boolean][] = [
  [/^text$/, (ns) => ns === "text"],
  [/^font$/, (ns) => ns === "font-weight"],
  [/^leading$/, (ns) => ns === "leading"],
  [/^tracking$/, (ns) => ns === "tracking"],
  [/^rounded/, (ns) => ns === "radius"],
  [/^shadow$/, (ns) => ns === "shadow"],
  [/^(-?[pm][xytrbl]?|gap(-[xy])?|w|h|size|min-[wh]|max-[wh]|inset(-[xy])?|top|right|bottom|left|basis|translate-[xy]|space-[xy])$/, (ns) => ns === null || ns === "spacing" || ns === "container"],
];
const SOURCE_EXT = /\.(tsx|jsx|ts|js|vue|svelte|astro|html|templ|css)$/;

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

function topLevelBlocks(css: string): { prelude: string; body: string }[] {
  const out: { prelude: string; body: string }[] = [];
  let depth = 0, bodyStart = 0, preludeStart = 0;
  for (let i = 0; i < css.length; i++) {
    const ch = css[i];
    if (ch === "{") {
      if (depth === 0) { bodyStart = i + 1; out.push({ prelude: css.slice(preludeStart, i).trim(), body: "" }); }
      depth++;
    } else if (ch === "}") {
      depth--;
      if (depth === 0) { out[out.length - 1].body = css.slice(bodyStart, i); preludeStart = i + 1; }
    } else if (ch === ";" && depth === 0) preludeStart = i + 1;
  }
  return out;
}

export function parseTokens(css: string): { tokens: Token[]; locked: string[]; varInTheme: boolean } {
  const tokens: Token[] = [];
  const locked: string[] = [];
  let varInTheme = false;
  for (const { prelude, body } of topLevelBlocks(css.replace(/\/\*[\s\S]*?\*\//g, ""))) {
    const block = /^@theme\b.*\binline\b/.test(prelude) ? "theme-inline"
      : /^@theme\b/.test(prelude) ? "theme"
      : /^(:root|html)$/.test(prelude) ? "root" : null;
    if (!block) continue;
    let flat = body;
    while (/\{[^{}]*\}/.test(flat)) flat = flat.replace(/\{[^{}]*\}/g, "");
    for (const m of flat.matchAll(/--([\w-]*\*?)\s*:\s*([^;]+);/g)) {
      const [name, value] = [m[1], m[2].trim()];
      if (name.endsWith("*")) {
        if (value === "initial") locked.push(name.replace(/-?\*$/, "") || "*");
        continue;
      }
      if (block === "theme" && value.includes("var(")) varInTheme = true;
      tokens.push({ name, value, block });
    }
  }
  return { tokens, locked, varInTheme };
}

export function namespaceOf(name: string): { ns: string; key: string } | null {
  if (name.includes("--")) return null;
  const ns = NAMESPACES.find((n) => name.startsWith(n + "-"));
  return ns ? { ns, key: name.slice(ns.length + 1) } : null;
}

function hexToOklab(hex: string): Oklab {
  const h = hex.length <= 5 ? hex.replace(/^#(.)(.)(.)(.?)$/, "#$1$1$2$2$3$3$4$4") : hex;
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(h.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return {
    L: 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s,
    a: 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s,
    b: 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s,
    alpha: h.length === 9 ? parseInt(h.slice(7, 9), 16) / 255 : 1,
  };
}

function splitTopLevel(s: string): string[] {
  const parts: string[] = [];
  let depth = 0, cur = "";
  for (const ch of s) {
    if (ch === "(") depth++;
    if (ch === ")") depth--;
    if (ch === "," && depth === 0) { parts.push(cur.trim()); cur = ""; } else cur += ch;
  }
  return [...parts, cur.trim()];
}

const num = (s: string) => (s.endsWith("%") ? parseFloat(s) / 100 : parseFloat(s));

export function resolveColor(value: string, vars: Map<string, string>, seen = new Set<string>()): Oklab | null {
  const v = value.trim();
  const ref = v.match(/^var\(--([\w-]+)\)$/);
  if (ref) {
    const next = vars.get(ref[1]);
    return next === undefined || seen.has(ref[1]) ? null : resolveColor(next, vars, new Set(seen).add(ref[1]));
  }
  if (v === "transparent") return { L: 0, a: 0, b: 0, alpha: 0 };
  if (/^#[0-9a-f]{3,8}$/i.test(v)) return hexToOklab(v);
  const lch = v.match(/^oklch\(\s*([\d.]+%?)\s+([\d.]+)\s+([\d.]+)(?:\s*\/\s*([\d.]+%?))?\s*\)$/);
  if (lch) {
    const h = (num(lch[3]) * Math.PI) / 180;
    const C = num(lch[2]);
    return { L: num(lch[1]), a: C * Math.cos(h), b: C * Math.sin(h), alpha: lch[4] ? num(lch[4]) : 1 };
  }
  const mix = v.match(/^color-mix\(\s*in\s+oklab\s*,(.*)\)$/s);
  if (!mix) return null;
  const [p, q] = splitTopLevel(mix[1]).map((part) => {
    const pm = part.match(/^(.*?)\s+([\d.]+)%$/s);
    return pm ? { c: pm[1], w: parseFloat(pm[2]) / 100 } : { c: part, w: NaN };
  });
  if (!p || !q) return null;
  const wq = !isNaN(q.w) ? q.w : !isNaN(p.w) ? 1 - p.w : 0.5;
  const wp = !isNaN(p.w) ? p.w : 1 - wq;
  const [cp, cq] = [resolveColor(p.c, vars, seen), resolveColor(q.c, vars, seen)];
  if (!cp || !cq) return null;
  const t = wq / (wp + wq);
  const lerp = (x: number, y: number) => x * (1 - t) + y * t;
  return { L: lerp(cp.L, cq.L), a: lerp(cp.a, cq.a), b: lerp(cp.b, cq.b), alpha: lerp(cp.alpha, cq.alpha) };
}

function luminance(c: Oklab): number {
  const l = (c.L + 0.3963377774 * c.a + 0.2158037573 * c.b) ** 3;
  const m = (c.L - 0.1055613458 * c.a - 0.0638541728 * c.b) ** 3;
  const s = (c.L - 0.0894841775 * c.a - 1.291485548 * c.b) ** 3;
  const clamp = (x: number) => Math.min(1, Math.max(0, x));
  const r = clamp(4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s);
  const g = clamp(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s);
  const b = clamp(-0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(fg: Oklab, bg: Oklab): number {
  const [hi, lo] = [luminance(fg), luminance(bg)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

function walk(dir: string, out: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    if (name === "node_modules" || name === "dist" || name.startsWith(".")) continue;
    const p = join(dir, name);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (SOURCE_EXT.test(name) && !/\.(test|spec|stories)\./.test(name)) out.push(p);
  }
  return out;
}

function tally<T>(items: T[]): [T, number][] {
  const m = new Map<T, number>();
  for (const i of items) m.set(i, (m.get(i) ?? 0) + 1);
  return [...m].sort((a, b) => b[1] - a[1]);
}

export function audit(themeCss: string, files: { path: string; text: string }[]): { findings: Finding[]; summary: Record<string, number> } {
  const { tokens, locked, varInTheme } = parseTokens(themeCss);
  const vars = new Map(tokens.map((t) => [t.name, t.value]));
  const markup = files.filter((f) => !f.path.endsWith(".css"));
  const markupText = markup.map((f) => f.text).join("\n");
  const allText = files.map((f) => f.text).join("\n") + "\n" + themeCss;
  const findings: Finding[] = [];
  const add = (check: string, severity: number, title: string, detail: string[]) => findings.push({ check, severity, title, detail });
  const rel = (p: string) => relative(process.cwd(), p);

  const usesMerge = /tailwind-variants|tailwind-merge|class-variance-authority/.test(allText);
  const mergeConfigured = /twMergeConfig|extendTailwindMerge/.test(allText);
  const ambiguous = tokens.flatMap((t) => {
    const ns = namespaceOf(t.name);
    return ns && MERGE_KNOWN[ns.ns] && !MERGE_KNOWN[ns.ns](ns.key) ? [{ cls: `${UTILITY_PREFIX[ns.ns] ?? ns.ns}-${ns.key}`, key: ns.key }] : [];
  });
  const unregistered = ambiguous.filter((a) => !mergeConfigured || !new RegExp(`["']${escape(a.key)}["']`).test(allText));
  if (usesMerge && unregistered.length) {
    add("merge", 1, `${unregistered.length} custom tokens tailwind-merge cannot classify${mergeConfigured ? "" : " (no merge config found)"}`, [
      "Merging can silently drop one of two classes that share a prefix (text-ui vs text-fg). Register each in the one shared merge config.",
      unregistered.map((a) => a.cls).join(", "),
    ]);
  }

  const dynamic = markup.flatMap((f) => [...f.text.matchAll(DYNAMIC)].map(() => rel(f.path)));
  if (dynamic.length) add("dynamic", 1, `${dynamic.length} class names built by interpolation, which Tailwind cannot detect`, tally(dynamic).map(([p, n]) => `${n}× ${p}`));

  const colorKeys = new Set(tokens.filter((t) => t.name.startsWith("color-")).map((t) => t.name.slice(6)));
  const pairs: string[] = [];
  for (const f of markup) {
    for (const lit of f.text.matchAll(/(["'`])((?:(?!\1)[^\\\n]|\\.)*)\1/g)) {
      const classes = lit[2].split(/\s+/).filter((c) => !c.includes(":"));
      const fg = classes.map((c) => c.match(/^text-([\w-]+)$/)?.[1]).find((k) => k && colorKeys.has(k));
      const bg = classes.map((c) => c.match(/^bg-([\w-]+)$/)?.[1]).find((k) => k && colorKeys.has(k));
      if (fg && bg) pairs.push(`${fg} on ${bg}`);
    }
  }
  for (const t of tokens) {
    const m = t.name.match(/^color-(.+)-(foreground|on)$/);
    if (m && colorKeys.has(m[1])) pairs.push(`${m[1]}-${m[2]} on ${m[1]}`);
  }
  const failing: string[] = [];
  let checked = 0;
  for (const [pair] of tally(pairs)) {
    const [fgKey, bgKey] = pair.split(" on ");
    const fg = resolveColor(`var(--color-${fgKey})`, vars);
    const bg = resolveColor(`var(--color-${bgKey})`, vars);
    if (!fg || !bg || fg.alpha < 1 || bg.alpha < 1) continue;
    checked++;
    const ratio = contrast(fg, bg);
    if (ratio < 4.5) failing.push(`${pair}: ${ratio.toFixed(2)}:1`);
  }
  if (failing.length) add("contrast", 2, `${failing.length} of ${checked} text/surface pairs below WCAG AA 4.5:1`, failing);

  if (varInTheme && /(\.dark|\[data-theme)[^{]*\{/.test(themeCss)) {
    add("theme-inline", 2, "@theme tokens reference var() while the theme is switched by selector", [
      "Move var()-referencing tokens to @theme inline, or the switched value never reaches the element.",
    ]);
  }

  const reaches = markup.flatMap((f) => [...f.text.matchAll(/\[&_[^\]]*?(\.[\w-]+|\[data-[\w-]+)[^\]]*\]/g)].map((m) => ({ path: rel(f.path), target: m[1] })));
  if (reaches.length) {
    add("reach", 3, `${reaches.length} [&_…] selectors restyle another component's internals`, [
      "Targets: " + tally(reaches.map((r) => r.target)).slice(0, 8).map(([t, n]) => `${t} ×${n}`).join(", "),
      ...tally(reaches.map((r) => r.path)).slice(0, 8).map(([p, n]) => `${n}× ${p}`),
    ]);
  }

  const arbitrary = markup.flatMap((f) =>
    [...f.text.matchAll(/(?<![\w&[-])(?:[a-z-]+:)*(-?[a-z][a-z0-9-]*?)-\[([^\]\s"'`]+)\](?![:/])/g)].filter((m) => !/^(group|peer|data|aria|has|not|in|supports|nth)(-|$)/.test(m[1])).map((m) => ({ utility: m[1], value: m[2], cls: `${m[1]}-[${m[2]}]` })),
  );
  const visual = arbitrary.filter((a) => VISUAL.test(a.utility) && !/^(var\(--|--)/.test(a.value));
  if (visual.length) {
    add("arbitrary-visual", 4, `${visual.length} arbitrary visual values (colour, type, radius, shadow, motion), each a missing token`, tally(visual.map((a) => a.cls)).slice(0, 12).map(([c, n]) => `${n}× ${c}`));
  }

  const equals = tally(arbitrary.flatMap((a) => {
    const fits = NAMESPACE_FOR.find(([re]) => re.test(a.utility))?.[1];
    const value = a.value.replace(/_/g, " ");
    const match = fits && tokens.find((t) => !t.name.includes("--") && t.value === value && !/^0[a-z%]*$/.test(value) && fits(namespaceOf(t.name)?.ns ?? null));
    return match ? [`${a.cls} → --${match.name}`] : [];
  }));
  if (equals.length) add("literal-equals-token", 4, `${equals.length} arbitrary values equal an existing token's value`, equals.map(([c, n]) => `${n}× ${c}`));

  const repeated = tally(arbitrary.filter((a) => !VISUAL.test(a.utility)).map((a) => a.cls)).filter(([, n]) => n > 1);
  if (repeated.length) add("repeated-literal", 5, `${repeated.length} layout literals repeat; name the relationship as a token`, repeated.slice(0, 12).map(([c, n]) => `${n}× ${c}`));

  const themeTokens = tokens.filter((t) => t.block !== "root" && !t.name.includes("--"));
  const noUtility = themeTokens.filter((t) => !namespaceOf(t.name));
  if (noUtility.length) {
    add("no-utility", 5, `${noUtility.length} @theme tokens sit outside Tailwind namespaces and generate no utility`, [
      "Rename into a namespace (--spacing-*, --container-*, --font-weight-*) so they become utilities, or move them to :root if only CSS reads them.",
      tally(noUtility.map((t) => `--${t.name.split("-")[0]}-*`)).map(([p, n]) => `${p} ×${n}`).join(", "),
    ]);
  }

  const unused = themeTokens.filter((t) => {
    const refs = allText.match(new RegExp(`--${escape(t.name)}(?![\\w-])`, "g"))?.length ?? 0;
    if (refs > 1) return false;
    const ns = namespaceOf(t.name);
    return !(ns && new RegExp(`[\\w)]-${escape(ns.key)}(?![\\w-])`).test(markupText));
  });
  if (unused.length) add("unused", 6, `${unused.length} tokens nothing references`, [unused.map((t) => `--${t.name}`).join(", ")]);

  const palette = markup.flatMap((f) => [...f.text.matchAll(PALETTE)].map((m) => m[0]));
  if (!locked.includes("color") && !locked.includes("*")) {
    add("palette", 6, `Default palette not locked (no --color-*: initial); ${palette.length} default-palette classes in use`, tally(palette).slice(0, 8).map(([c, n]) => `${n}× ${c}`));
  }

  findings.sort((a, b) => a.severity - b.severity);
  const summary: Record<string, number> = {
    unregisteredMergeTokens: usesMerge ? unregistered.length : 0,
    dynamicClasses: dynamic.length,
    contrastFailures: failing.length,
    reaches: reaches.length,
    arbitrary: arbitrary.length,
    arbitraryVisual: visual.length,
    noUtilityTokens: noUtility.length,
    unusedTokens: unused.length,
    paletteClasses: palette.length,
  };
  return { findings, summary };
}

function main(argv: string[]): void {
  const themes: string[] = [], css: string[] = [], dirs: string[] = [];
  let json = false;
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === "--theme") themes.push(argv[++i]);
    else if (argv[i] === "--css") css.push(argv[++i]);
    else if (argv[i] === "--json") json = true;
    else dirs.push(argv[i]);
  }
  if (!themes.length || !dirs.length) {
    console.error("usage: audit.ts --theme <theme.css> [--css <file.css>]... [--json] <src-dir>...");
    process.exit(2);
  }
  const cssPaths = [...themes, ...css].map((p) => resolve(p));
  const themeCss = cssPaths.map((p) => readFileSync(p, "utf8")).join("\n");
  const files = dirs.flatMap((d) => walk(d)).filter((p) => !cssPaths.includes(resolve(p))).map((path) => ({ path, text: readFileSync(path, "utf8") }));
  const { findings, summary } = audit(themeCss, files);
  if (json) {
    console.log(JSON.stringify({ summary, findings }, null, 2));
    return;
  }
  console.log("Summary: " + Object.entries(summary).map(([k, v]) => `${k}=${v}`).join("  "));
  for (const f of findings) {
    console.log(`\n[${f.severity}] ${f.check}: ${f.title}`);
    for (const d of f.detail) console.log("    " + d);
  }
}

if (import.meta.main ?? process.argv[1]?.endsWith("audit.ts")) main(process.argv.slice(2));
