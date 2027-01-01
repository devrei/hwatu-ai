import { afterEach, expect, test, vi } from "vitest";

vi.mock("server-only", () => ({}));

import { iconResponse, ogResponse } from "./og";

afterEach(() => vi.restoreAllMocks());

test("renders share images and icons without fetching fonts", async () => {
  const originalFetch = globalThis.fetch;
  const fetch = vi.spyOn(globalThis, "fetch").mockImplementation((input, init) => {
    if (typeof input === "string" && input.startsWith("data:")) return originalFetch(input, init);
    throw new Error("network unavailable");
  });
  const image = await ogResponse(
    <div style={{ fontFamily: "Noto Sans KR", fontWeight: 700 }}>화투 · Español</div>,
  );
  const icon = await iconResponse(48, false);

  for (const response of [image, icon]) {
    expect(response.headers.get("content-type")).toContain("image/png");
    const bytes = new Uint8Array(await response.arrayBuffer());
    expect([...bytes.slice(0, 8)]).toEqual([137, 80, 78, 71, 13, 10, 26, 10]);
  }
  expect(fetch.mock.calls.every(([input]) => typeof input === "string" && input.startsWith("data:"))).toBe(true);
});
