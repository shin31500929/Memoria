import { describe, expect, it } from "vitest";
import { bookSizeFor } from "./bookSize";

describe("bookSizeFor", () => {
  it("縦長のスマホでは1ページで画面いっぱいに表示する", () => {
    expect(bookSizeFor(390, 664)).toEqual({ pageWidth: 390, pageHeight: 664, single: true });
  });

  it("横向きの画面では見開きで高さいっぱいに表示する", () => {
    const size = bookSizeFor(1440, 900);
    expect(size.single).toBe(false);
    expect(size.pageHeight).toBeGreaterThan(897);
  });

  it("どの大きさの画面でもはみ出さない", () => {
    for (const [w, h] of [[320, 568], [390, 844], [430, 932], [750, 342], [810, 1080], [1280, 620], [1920, 950], [3440, 1440], [900, 900]]) {
      const { pageWidth, pageHeight, single } = bookSizeFor(w, h);
      expect(pageWidth * (single ? 1 : 2)).toBeLessThanOrEqual(w);
      expect(pageHeight).toBeLessThanOrEqual(h);
    }
  });
});
