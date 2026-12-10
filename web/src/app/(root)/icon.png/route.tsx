import { iconResponse } from "@/lib/og";

// Browser tabs and bookmarks. Drawn at build, written as a real .png file.
export const dynamic = "force-static";

export function GET() {
  return iconResponse(512, true);
}
