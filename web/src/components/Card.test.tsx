import { render, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";

import { Card } from "./Card";

describe("Card", () => {
  test("is named for screen readers in the page's language", () => {
    render(
      <>
        <Card id="08-animal" locale="en" />
        <Card id="11-double-junk" locale="ko" />
      </>,
    );
    expect(screen.getByRole("img", { name: "August animal" })).toBeTruthy();
    expect(screen.getByRole("img", { name: "11월 쌍피" })).toBeTruthy();
  });

  test("shows the card's own image", () => {
    render(<Card id="01-bright" locale="en" />);
    expect(screen.getByRole("img").getAttribute("src")).toContain("01-bright.webp");
  });

  test("small and large are different sizes from the default", () => {
    render(
      <>
        <Card id="01-bright" locale="en" />
        <Card id="01-bright" locale="en" small />
        <Card id="01-bright" locale="en" large />
      </>,
    );
    const classes = screen.getAllByRole("img").map((img) => img.className);
    expect(new Set(classes).size).toBe(3);
  });
});
