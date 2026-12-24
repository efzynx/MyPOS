import { readFileSync } from "node:fs";

const source = readFileSync(new URL("../src/lib/i18n.ts", import.meta.url), "utf8");

function keysFor(locale) {
  const start = source.indexOf(`${locale}: {`);
  const end = source.indexOf("\n  },", start);
  const block = source.slice(start, end);
  return [...block.matchAll(/^\s{4}(\w+):/gm)].map((match) => match[1]).sort();
}

const en = keysFor("en");
const id = keysFor("id");
if (JSON.stringify(en) !== JSON.stringify(id)) {
  console.error("Language keys differ", { en, id });
  process.exit(1);
}
console.log(`Language parity ok: ${en.length} keys`);
