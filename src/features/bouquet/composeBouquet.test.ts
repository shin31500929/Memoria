import { describe, expect, it } from "vitest";
import { BOUQUET_WIDTH, layoutFlowers } from "./composeBouquet";

describe("layoutFlowers", () => {
  it("places one flower per photo", () => {
    expect(layoutFlowers(0)).toHaveLength(0);
    expect(layoutFlowers(12)).toHaveLength(12);
  });

  it("keeps every flower inside the image", () => {
    for (const count of [1, 5, 30, 100]) {
      for (const f of layoutFlowers(count)) {
        expect(f.x - f.r).toBeGreaterThanOrEqual(0);
        expect(f.x + f.r).toBeLessThanOrEqual(BOUQUET_WIDTH);
        expect(f.y - f.r).toBeGreaterThan(160);
      }
    }
  });

  it("shrinks flowers as photos increase", () => {
    expect(layoutFlowers(50)[0].r).toBeLessThan(layoutFlowers(3)[0].r);
  });

  it("draws from back (top) to front (bottom)", () => {
    const ys = layoutFlowers(20).map((f) => f.y);
    expect([...ys].sort((a, b) => a - b)).toEqual(ys);
  });
});
