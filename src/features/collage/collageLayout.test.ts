import { describe, expect, it } from "vitest";
import { collageFrames, MAX_COLLAGE_PHOTOS, MIN_COLLAGE_PHOTOS } from "./collageLayout";

const counts = Array.from({ length: MAX_COLLAGE_PHOTOS - MIN_COLLAGE_PHOTOS + 1 }, (_, i) => i + MIN_COLLAGE_PHOTOS);

describe("collageFrames", () => {
  for (const layout of ["grid", "feature", "scatter"] as const) {
    it.each(counts)(`${layout}: %i枚すべてを範囲の中に並べる`, (count) => {
      const frames = collageFrames(layout, count);
      expect(frames).toHaveLength(count);
      for (const f of frames) {
        expect(f.x).toBeGreaterThanOrEqual(0);
        expect(f.y).toBeGreaterThanOrEqual(0);
        expect(f.x + f.width).toBeLessThanOrEqual(100.001);
        expect(f.y + f.height).toBeLessThanOrEqual(100.001);
      }
    });
  }

  it.each(counts)("grid・feature: %i枚で隙間も重なりもない", (count) => {
    for (const layout of ["grid", "feature"] as const) {
      const area = collageFrames(layout, count).reduce((sum, f) => sum + f.width * f.height, 0);
      expect(area).toBeCloseTo(100 * 100);
    }
  });

  it("feature では1枚目がいちばん大きい", () => {
    for (const count of counts) {
      const [first, ...rest] = collageFrames("feature", count).map((f) => f.width * f.height);
      expect(first).toBeGreaterThan(Math.max(...rest));
    }
  });
});
