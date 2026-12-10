import { iconResponse } from "@/lib/og";

// The home screen on Apple devices; iOS rounds the corners itself. Drawn at build, written as a real .png file.
export const dynamic = "force-static";

export function GET() {
  return iconResponse(180, false);
}
