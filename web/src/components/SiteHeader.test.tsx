import { act, fireEvent, screen } from "@testing-library/react";
import { describe, expect, test, vi } from "vitest";

import { renderIn } from "@/test/render";

import { SiteHeader } from "./SiteHeader";

// The header changes language through the router; here we only need to see
// where it would go.
const push = vi.fn();
let pathname = "/en/";
vi.mock("next/navigation", () => ({ useRouter: () => ({ push }), usePathname: () => pathname }));

const html = document.documentElement;

describe("SiteHeader", () => {
  test("offers the three themes, Spotlight Gold first", () => {
    renderIn(<SiteHeader />);
    const options = screen.getAllByRole("option").filter((o) => o.closest("select")?.value !== "en");
    expect(options.map((o) => o.textContent)).toEqual(["Spotlight Gold", "Midnight Jade", "Clean White"]);
  });

  test("choosing a theme changes the page and remembers it", () => {
    renderIn(<SiteHeader />);
    fireEvent.change(screen.getByLabelText("Theme"), { target: { value: "white" } });
    expect(html.dataset.theme).toBe("white");
    expect(localStorage.getItem("hwatu.theme")).toBe("white");
    expect((screen.getByLabelText("Theme") as HTMLSelectElement).value).toBe("white");
  });

  // Switching language rebuilds <html> with the default theme; the header
  // must put the saved one back.
  test("applies the saved theme when it mounts", async () => {
    localStorage.setItem("hwatu.theme", "jade");
    html.dataset.theme = "gold";
    await act(async () => renderIn(<SiteHeader />, "ko"));
    expect(html.dataset.theme).toBe("jade");
    expect((screen.getByLabelText("테마") as HTMLSelectElement).value).toBe("jade");
  });

  test("ignores a saved value that is not a theme", async () => {
    localStorage.setItem("hwatu.theme", "neon");
    await act(async () => renderIn(<SiteHeader />));
    expect(html.dataset.theme).toBe("gold");
  });

  // The trailing slash comes from the site's config, which tests do not load.
  test("links lead to pages in the current language", () => {
    renderIn(<SiteHeader />, "ko");
    expect(screen.getByRole("link", { name: "게임 방법" }).getAttribute("href")).toMatch(/^\/ko\/rules\/?$/);
    expect(screen.getByRole("link", { name: "게임" }).getAttribute("href")).toMatch(/^\/ko\/games\/?$/);
    expect(screen.getByRole("link", { name: "카드" }).getAttribute("href")).toMatch(/^\/ko\/months\/?$/);
    expect(screen.getByRole("link", { name: "작동 방식" }).getAttribute("href")).toMatch(/^\/ko\/how\/?$/);
  });

  test("changing language keeps the same page", () => {
    window.history.pushState({}, "", "/en/months/2/");
    renderIn(<SiteHeader />);
    fireEvent.change(screen.getByLabelText("Language"), { target: { value: "ko" } });
    expect(push).toHaveBeenCalledWith("/ko/months/2/");
  });

  test("changing language keeps a shared move and a section link", () => {
    window.history.pushState({}, "", "/en/replays/x/?move=12#top");
    renderIn(<SiteHeader />);
    fireEvent.change(screen.getByLabelText("Language"), { target: { value: "es-MX" } });
    expect(push).toHaveBeenCalledWith("/es-MX/replays/x/?move=12#top");
  });

  test("the tab for the current section is marked, on its sub-pages too", () => {
    pathname = "/en/months/8/";
    renderIn(<SiteHeader />);
    const nav = screen.getByRole("navigation", { name: "Sections" });
    expect(nav.querySelector('[aria-current="page"]')?.textContent).toBe("Cards");
    pathname = "/en/";
  });
});
