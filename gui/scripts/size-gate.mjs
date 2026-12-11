// size-gate: gzip size of a build, per file and summed, first load apart
// from the rest. First load is what index.html references directly; the
// rest is loaded on demand.
//
//   node scripts/size-gate.mjs <dist dir> [--gate <KB>] [--first-load-gate <KB>]
// The default budgets are 700 KB total and 450 KB for the initial load.
// Pass a flag to override its corresponding budget.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, extname, posix, sep } from "node:path";
import { gzipSync } from "node:zlib";

const [dist, ...rest] = process.argv.slice(2);
if (!dist) {
  console.error("usage: size-gate <dist dir> [--gate <KB>]");
  process.exit(2);
}
function gateValue(name) {
  const index = rest.indexOf(name);
  if (index < 0) return null;
  const value = Number(rest[index + 1]);
  if (!Number.isFinite(value) || value <= 0) {
    console.error(`${name} requires a positive KB value`);
    process.exit(2);
  }
  return value;
}

const gateKB = gateValue("--gate") ?? 700;
const firstLoadGateKB = gateValue("--first-load-gate") ?? 450;

function* walk(dir) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) yield* walk(p);
    else yield p;
  }
}

const html = readFileSync(join(dist, "index.html"), "utf8");
const firstLoad = new Set(
  [...html.matchAll(/(?:src|href)="\.?\/?([^"]+\.(?:js|css))"/g)].map(
    (m) => posix.normalize(m[1].replaceAll("\\", "/")),
  ),
);

const rows = [];
const files = new Map();
for (const file of walk(dist)) {
  const ext = extname(file);
  if (ext !== ".js" && ext !== ".css") continue;
  const rel = relative(dist, file).split(sep).join("/");
  if (/^(?:sw|workbox-[^/]+|registerSW)\.js$/.test(rel)) continue;
  const row = {
    file: rel,
    ext,
    raw: statSync(file).size,
    gzip: gzipSync(readFileSync(file)).length,
    first: firstLoad.has(rel),
  };
  rows.push(row);
  files.set(rel, file);
}

// HTML names the entry chunk, while Rollup may place its static dependencies
// in separate files. Include that static import closure in the first-load
// figure; dynamic imports remain on-demand and are counted in the total only.
const pending = [...firstLoad].filter((file) => file.endsWith(".js"));
const visited = new Set();
while (pending.length) {
  const from = pending.pop();
  if (visited.has(from)) continue;
  visited.add(from);
  const sourcePath = files.get(from);
  if (!sourcePath) continue;
  const source = readFileSync(sourcePath, "utf8");
  const imports = /(?:\bfrom\s*|\bimport\s*)["']([^"']+)["']/g;
  for (const match of source.matchAll(imports)) {
    const specifier = match[1].split("?", 1)[0];
    if (!specifier.endsWith(".js") || /^(?:[a-z]+:|\/\/)/i.test(specifier))
      continue;
    const target = posix.normalize(
      specifier.startsWith("/")
        ? specifier.replace(/^\/+/, "")
        : posix.join(posix.dirname(from), specifier),
    );
    if (files.has(target) && !firstLoad.has(target)) {
      firstLoad.add(target);
      pending.push(target);
    }
  }
}

for (const row of rows) row.first = firstLoad.has(row.file);
rows.sort((a, b) => b.gzip - a.gzip);
const kb = (n) => (n / 1024).toFixed(1).padStart(7);
for (const r of rows)
  console.log(
    `${kb(r.gzip)} KB gzip  ${kb(r.raw)} KB raw  ${r.first ? "first" : "lazy "}  ${r.file}`,
  );
const sum = (pred) => rows.filter(pred).reduce((s, r) => s + r.gzip, 0);
const total = sum(() => true);
const firstLoadTotal = sum((r) => r.first);
console.log(
  `\nJS ${kb(sum((r) => r.ext === ".js"))} KB, CSS ${kb(sum((r) => r.ext === ".css"))} KB, total ${kb(total)} KB gzip; first load ${kb(firstLoadTotal)} KB gzip (HTML entry + static imports)`,
);
if (gateKB !== null && total > gateKB * 1024) {
  console.log(`over the ${gateKB} KB gate`);
  process.exit(1);
}
if (firstLoadGateKB !== null && firstLoadTotal > firstLoadGateKB * 1024) {
  console.log(`first load is over the ${firstLoadGateKB} KB gate`);
  process.exit(1);
}
