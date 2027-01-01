import type { CollageLayout } from "../../api/types";

/** コラージュに並べられる写真の枚数（バックエンドと同じ値）。 */
export const MIN_COLLAGE_PHOTOS = 2;
export const MAX_COLLAGE_PHOTOS = 9;

/** 写真1枚の位置と大きさ（写真を並べる範囲に対する％）と、傾き（度）。 */
export type CollageFrame = { x: number; y: number; width: number; height: number; rotate: number };

/** 枚数ごとの、各段に並べる写真の数。 */
const GRID_ROWS: Record<number, number[]> = {
  1: [1],
  2: [1, 1],
  3: [1, 2],
  4: [2, 2],
  5: [2, 3],
  6: [2, 2, 2],
  7: [2, 3, 2],
  8: [3, 2, 3],
  9: [3, 3, 3],
};

/** 「1枚を大きく」で、大きな写真の下に並べる段。 */
const SUB_ROWS: Record<number, number[]> = {
  1: [1],
  2: [2],
  3: [3],
  4: [2, 2],
  5: [2, 3],
  6: [3, 3],
  7: [3, 4],
  8: [4, 4],
};

/** 「散りばめる」での写真の傾き。隣どうしが同じ向きにならないように並べる。 */
const TILTS = [-4, 3, 2.5, -3, 4, -2.5, -3.5, 2, 3.5];

/** rows の段組みを、上端 top・高さ height の範囲に隙間なく並べる。 */
function placeRows(rows: number[], top: number, height: number): CollageFrame[] {
  const rowHeight = height / rows.length;
  return rows.flatMap((columns, row) =>
    Array.from({ length: columns }, (_, column) => ({
      x: (100 / columns) * column,
      y: top + rowHeight * row,
      width: 100 / columns,
      height: rowHeight,
      rotate: 0,
    })),
  );
}

/** 並べ方と枚数から、各写真の位置を決める。写真の順番と同じ順で返す。 */
export function collageFrames(layout: CollageLayout, count: number): CollageFrame[] {
  const n = Math.min(count, MAX_COLLAGE_PHOTOS);
  if (n <= 0) return [];
  if (layout === "feature" && n > 1) {
    const rows = SUB_ROWS[n - 1];
    const main = rows.length > 1 ? 50 : 62;
    return [{ x: 0, y: 0, width: 100, height: main, rotate: 0 }, ...placeRows(rows, main, 100 - main)];
  }
  const grid = placeRows(GRID_ROWS[n], 0, 100);
  if (layout !== "scatter") return grid;
  return grid.map((frame, i) => {
    // 1枚だけの段は横に広がりすぎるので幅を抑え、左右に交互に寄せる。
    const alone = frame.width === 100;
    const width = alone ? 72 : frame.width;
    const x = alone ? (i % 2 === 0 ? 4 : 24) : frame.x;
    return { ...frame, x, width, rotate: TILTS[i] };
  });
}
