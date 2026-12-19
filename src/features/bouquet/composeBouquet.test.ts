import { describe, expect, it } from "vitest";
import { BOUQUET_WIDTH, layoutBouquet, layoutFlowers } from "./composeBouquet";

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
    // 60枚までは同じマス目（空いたマスは花）、それを超えるとマスが小さくなる。
    expect(layoutFlowers(3)[0].r).toBe(layoutFlowers(60)[0].r);
    expect(layoutFlowers(100)[0].r).toBeLessThan(layoutFlowers(60)[0].r);
  });

  it("fills every empty slot with a flower", () => {
    const empty = layoutBouquet(0);
    expect(empty.flowers).toHaveLength(0);
    expect(empty.fillers.length).toBeGreaterThanOrEqual(60);
    const some = layoutBouquet(20);
    expect(some.flowers.length + some.fillers.length).toBe(empty.fillers.length);
  });

  it("draws from back (top) to front (bottom)", () => {
    const ys = layoutFlowers(20).map((f) => f.y);
    expect([...ys].sort((a, b) => a - b)).toEqual(ys);
  });
});
