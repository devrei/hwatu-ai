import { screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";

import { renderIn } from "@/test/render";

import { SiteFooter } from "./SiteFooter";

describe("SiteFooter", () => {
  test("says the AI output is recorded, and gives the licence", () => {
    renderIn(<SiteFooter />);
    expect(screen.getByRole("contentinfo").textContent).toMatch(/recorded run of a real model/);
    expect(screen.getByRole("contentinfo").textContent).toMatch(/MIT licence/);
  });

  test("speaks Korean on Korean pages", () => {
    renderIn(<SiteFooter />, "ko");
    expect(screen.getByRole("contentinfo").textContent).toMatch(/실제 모델의 기록/);
  });
});
