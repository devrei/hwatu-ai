// Copies the small card images from the repo's assets into public/, so the
// committed art has one home (assets/cards/) and the site still serves it.
import { cpSync, mkdirSync, readdirSync } from "node:fs";

const from = new URL("../../assets/cards/small/", import.meta.url);
const to = new URL("../public/cards/", import.meta.url);
mkdirSync(to, { recursive: true });
const cards = readdirSync(from).filter((f) => f.endsWith(".webp"));
for (const f of cards) cpSync(new URL(f, from), new URL(f, to));
console.log(`copied ${cards.length} card images`);
