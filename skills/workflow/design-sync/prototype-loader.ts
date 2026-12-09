import { readFileSync } from "node:fs";
import vm from "node:vm";

const root = new URL("../prototype/", import.meta.url);

const files = [
  "data.js",
  "data/home.js",
  "data/tickets.js",
];

type Loose = Record<string, any>;

export type Prototype = { VIEW: Record<string, Loose> } & Loose;

export function loadPrototype(): Prototype {
  const window: Loose = {};
  const context = vm.createContext({ window });
  for (const file of files) vm.runInContext(readFileSync(new URL(file, root), "utf8"), context, { filename: file });
  return window as Prototype;
}
