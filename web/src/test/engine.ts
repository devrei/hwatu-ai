import { readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

// Starts the real engine, compiled to WebAssembly, as the browser would.
// `npm test` builds it first (pretest). loadEngine() then finds it running.
const DIR = path.join(process.cwd(), "public", "engine");

let started: Promise<void> | null = null;

export function startEngine(): Promise<void> {
  started ??= (async () => {
    await import(/* @vite-ignore */ pathToFileURL(path.join(DIR, "wasm_exec.js")).href);
    const go = new globalThis.Go();
    const { instance } = await WebAssembly.instantiate(readFileSync(path.join(DIR, "hwatu.wasm")), go.importObject);
    void go.run(instance); // runs until the test process ends
    if (!globalThis.hwatu) throw new Error("the engine did not start: run `npm test`, which builds it first");
  })();
  return started;
}
