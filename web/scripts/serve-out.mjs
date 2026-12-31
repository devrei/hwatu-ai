// Serves the built site in out/ the way GitHub Pages does: "/en/" is
// out/en/index.html, "/en/rules" is out/en/rules/index.html, and anything
// missing gets out/404.html. Used by the browser tests.
//
// With BASE_PATH (say /hwatu-ai) the site is served only under that prefix, as
// on GitHub Pages, so a link that forgets the prefix gets the 404 page.
import { createReadStream, existsSync, statSync } from "node:fs";
import { createServer } from "node:http";
import path from "node:path";

const ROOT = path.resolve(import.meta.dirname, "..", "out");
const PORT = Number(process.argv[2] ?? 4400);
const BASE = process.env.BASE_PATH ?? "";
const TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".css": "text/css",
  ".json": "application/json",
  ".txt": "text/plain; charset=utf-8",
  ".wasm": "application/wasm",
  ".webp": "image/webp",
  ".png": "image/png",
  ".svg": "image/svg+xml",
  ".woff2": "font/woff2",
  ".ico": "image/x-icon",
};

function find(urlPath) {
  if (BASE) {
    if (urlPath !== BASE && !urlPath.startsWith(`${BASE}/`)) return null;
    urlPath = urlPath.slice(BASE.length) || "/";
  }
  const clean = path.normalize(decodeURIComponent(urlPath)).replace(/^(\.\.[/\\])+/, "");
  const file = path.join(ROOT, clean);
  if (!file.startsWith(ROOT)) return null; // never serve outside out/
  if (existsSync(file) && statSync(file).isFile()) return file;
  const index = path.join(file, "index.html");
  if (existsSync(index)) return index;
  if (existsSync(`${file}.html`)) return `${file}.html`;
  return null;
}

createServer((req, res) => {
  const url = new URL(req.url ?? "/", "http://localhost");
  const file = find(url.pathname);
  const status = file ? 200 : 404;
  const body = file ?? path.join(ROOT, "404.html");
  res.writeHead(status, { "content-type": TYPES[path.extname(body)] ?? "application/octet-stream" });
  createReadStream(body).pipe(res);
}).listen(PORT, () => console.log(`serving out/ on http://localhost:${PORT}${BASE}/`));
