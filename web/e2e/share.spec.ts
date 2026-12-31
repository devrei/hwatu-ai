import { BASE, expect, test } from "./fixtures";

const REPLAY = "2026-12-10-gogo-vs-imo";

test.describe("share images and tags", () => {
  for (const path of ["/en/", "/ko/rules/", `/es-MX/replays/${REPLAY}/`, "/en/months/8/"]) {
    test(`${path} has a title, a share card and an image that exists`, async ({ page, request }) => {
      await page.goto(path);
      const og = (name: string) => page.locator(`meta[property="og:${name}"]`).getAttribute("content");
      expect(await og("title")).toBeTruthy();
      expect(await og("description")).toBeTruthy();
      expect(await page.locator('meta[name="twitter:card"]').getAttribute("content")).toBe("summary_large_image");
      // Each language's copy of the page is named, for search engines and link previews.
      await expect(page.locator('link[rel="alternate"][hreflang]')).toHaveCount(4);
      // The image URL is absolute (for the published site); fetch its path here.
      const image = new URL((await og("image"))!);
      expect(image.pathname).toMatch(/\/og\.png$/);
      const res = await request.get(image.pathname);
      expect(res.status()).toBe(200);
      expect(res.headers()["content-type"]).toBe("image/png");
    });
  }

  test("a replay's share card names the players and the result", async ({ page }) => {
    await page.goto(`/en/replays/${REPLAY}/`);
    expect(await page.locator('meta[property="og:title"]').getAttribute("content")).toBe("gogo vs imo — Hwatu Arena");
    expect(await page.locator('meta[property="og:description"]').getAttribute("content")).toMatch(/^imo won 16 points\. /);
    expect(await page.locator('meta[property="og:image"]').getAttribute("content")).toMatch(`/en/replays/${REPLAY}/og.png`);
  });
});

test.describe("sharing a move", () => {
  test("a link with ?move= opens the replay at that move", async ({ page }) => {
    await page.goto(`/en/replays/${REPLAY}/?move=5`);
    await expect(page.getByText(/^Move 5 of \d+$/)).toBeVisible();
    await expect(page.getByRole("button", { name: "Share move 5" })).toBeVisible();
  });

  // Each test waits for what the reader would see, never for time: a button's
  // name ("Share move 2") exists only once the page is live and at that move.
  test("on a desktop the button copies a link to this move", async ({ page, context, isMobile }) => {
    test.skip(isMobile, "phones open their own share sheet");
    await context.grantPermissions(["clipboard-read", "clipboard-write"]);
    await page.goto(`/en/replays/${REPLAY}/?move=2`);
    await page.getByRole("button", { name: "Share move 2" }).click();
    await expect(page.getByRole("status").filter({ hasText: "Link copied" })).toBeVisible();
    const copied = await page.evaluate(() => navigator.clipboard.readText());
    expect(new URL(copied).pathname + new URL(copied).search).toBe(`${BASE}/en/replays/${REPLAY}/?move=2`);
  });

  test("on a desktop the arrow keys step the replay, one move a press", async ({ page, isMobile }) => {
    test.skip(isMobile, "phones have no arrow keys");
    await page.goto(`/en/replays/${REPLAY}/`);
    // The keys work once the page is interactive, which can take a moment on a
    // slow machine: press until the first one moves the replay, never past it.
    const position = page.getByText(/^Move \d+ of \d+$/);
    await expect(async () => {
      if (/^Move 0 /.test((await position.textContent()) ?? "")) await page.keyboard.press("ArrowRight");
      await expect(position).toHaveText(/^Move 1 of/, { timeout: 1000 });
    }).toPass();
    await page.keyboard.press("ArrowRight");
    await expect(position).toHaveText(/^Move 2 of/);
    await page.keyboard.press("ArrowLeft");
    await expect(position).toHaveText(/^Move 1 of/);
  });

  test("on a phone the button opens the share sheet with the move's link", async ({ page, isMobile }) => {
    test.skip(!isMobile, "desktops copy the link instead");
    await page.addInitScript(() => {
      (window as unknown as { shared: unknown[] }).shared = [];
      navigator.share = async (data) => {
        (window as unknown as { shared: unknown[] }).shared.push(data);
      };
    });
    await page.goto(`/en/replays/${REPLAY}/?move=3`);
    await page.getByRole("button", { name: "Share move 3" }).click();
    const shared = await page.evaluate(() => (window as unknown as { shared: { title: string; url: string }[] }).shared);
    expect(shared).toHaveLength(1);
    const [sheet] = shared;
    expect(sheet?.title).toBe("gogo vs imo");
    const url = new URL(sheet?.url ?? "");
    expect(url.pathname + url.search).toBe(`${BASE}/en/replays/${REPLAY}/?move=3`);
  });
});

test("every page, the front door too, links the site icon and it loads", async ({ page, request }) => {
  for (const path of ["/", "/en/", "/es-MX/months/8/"]) {
    await page.goto(path);
    for (const rel of ["icon", "apple-touch-icon"]) {
      const href = await page.locator(`head link[rel="${rel}"]`).getAttribute("href");
      expect(href, `${path} ${rel}`).toMatch(/icon\.png$/);
      const res = await request.get(href!);
      expect(res.headers()["content-type"]).toBe("image/png");
    }
    if (path === "/") await page.waitForURL(/\/en\/$/);
  }
});
