import { fireEvent, screen } from "@testing-library/react";
import { beforeAll, describe, expect, test } from "vitest";

import { startEngine } from "@/test/engine";
import { renderIn } from "@/test/render";

import { PointsCalculator } from "./PointsCalculator";

beforeAll(startEngine);

// The score, as the meter announces it.
const meter = () => screen.getByRole("img", { name: /of the 7 points needed to stop/ }).getAttribute("aria-label");

describe("PointsCalculator (scored by the engine)", () => {
  test("an empty pile scores nothing", async () => {
    renderIn(<PointsCalculator />);
    await screen.findByRole("group", { name: "Example piles" });
    expect(meter()).toBe("0 of the 7 points needed to stop");
  });

  test("three brights score 3, but 2 with the rain bright", async () => {
    renderIn(<PointsCalculator />);
    fireEvent.click(await screen.findByRole("button", { name: "Three brights" }));
    expect(meter()).toBe("3 of the 7 points needed to stop");
    fireEvent.click(screen.getByRole("button", { name: "Three with the rain bright" }));
    expect(meter()).toBe("2 of the 7 points needed to stop");
  });

  test("the five birds score godori, 5 points", async () => {
    renderIn(<PointsCalculator />);
    fireEvent.click(await screen.findByRole("button", { name: "Godori birds" }));
    expect(meter()).toBe("5 of the 7 points needed to stop");
  });

  test("picking cards by hand adds them to the pile", async () => {
    renderIn(<PointsCalculator />);
    await screen.findByRole("group", { name: "Example piles" });
    for (const name of ["January ribbon", "February ribbon", "March ribbon"]) {
      fireEvent.click(screen.getByRole("button", { name }));
    }
    expect(meter()).toBe("3 of the 7 points needed to stop");
    fireEvent.click(screen.getByRole("button", { name: "Clear" }));
    expect(meter()).toBe("0 of the 7 points needed to stop");
  });
});
