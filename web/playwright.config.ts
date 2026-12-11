import { defineConfig, devices } from "@playwright/test";

// Browser tests run against the built static site (npm run test:e2e builds
// it first), served as GitHub Pages would serve it. With BASE_PATH set, the
// site is built and served under that prefix, and fixtures.ts adds it to
// every page the tests open.
const PORT = 4400;
const BASE = process.env.BASE_PATH ?? "";

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  reporter: "list",
  use: { baseURL: `http://localhost:${PORT}` },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"] } },
    { name: "phone", use: { ...devices["Pixel 7"] } },
  ],
  webServer: {
    command: `node scripts/serve-out.mjs ${PORT}`,
    url: `http://localhost:${PORT}${BASE}/en/`,
    reuseExistingServer: false,
  },
});
