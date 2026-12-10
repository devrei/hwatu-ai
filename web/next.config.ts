import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// The site is exported as plain static files (the `out/` folder), so it can
// be served free from GitHub Pages: no server, no hosting bill.
// On GitHub Pages the site lives under /<repo-name>/, set through BASE_PATH.
const basePath = process.env.BASE_PATH ?? "";

const nextConfig: NextConfig = {
  output: "export",
  // /en/ is written as en/index.html, which every static host serves.
  trailingSlash: true,
  basePath,
  env: { NEXT_PUBLIC_BASE_PATH: basePath },
  // Static export has no image server; the card images are already small WebP files.
  images: { unoptimized: true },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

// next-intl finds the translations for each language via src/i18n/request.ts.
export default createNextIntlPlugin()(nextConfig);
