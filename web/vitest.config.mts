import path from "node:path";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// One runner for every test: plain modules in src/lib and the components,
// each test file next to the file it tests. Components render in jsdom, a
// browser simulated in Node.
export default defineConfig({
  plugins: [react()],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "src") } },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/test/setup.ts"],
    // Node 25 has its own localStorage, which hides jsdom's; turn it off.
    execArgv: ["--no-experimental-webstorage"],
  },
});
