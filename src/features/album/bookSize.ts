import { useEffect, useState } from "react";

/** ページの縦横比（高さ ÷ 幅）。スマホの縦長の画面では、画面に合わせて MAX まで縦に伸ばす。 */
const PAGE_RATIO = 460 / 320;
const MAX_PAGE_RATIO = 1.85;

export type BookSize = {
  pageWidth: number;
  pageHeight: number;
  /** 1ページずつ表示するか（縦向きの画面）。横向きの画面では見開きにする。 */
  single: boolean;
};

/** 画面からはみ出さず、いちばん大きく表示できる本の大きさを求める。 */
export function bookSizeFor(viewportWidth: number, viewportHeight: number): BookSize {
  const single = viewportHeight >= viewportWidth;
  const maxWidth = single ? viewportWidth : viewportWidth / 2;
  const ratio = single
    ? Math.min(MAX_PAGE_RATIO, Math.max(PAGE_RATIO, viewportHeight / viewportWidth))
    : PAGE_RATIO;
  const pageWidth = Math.max(1, Math.floor(Math.min(maxWidth, viewportHeight / ratio)));
  return { pageWidth, pageHeight: Math.max(1, Math.min(viewportHeight, Math.round(pageWidth * ratio))), single };
}

/** 画面の大きさに合わせた本の大きさ。画面の回転やウィンドウの変更にも追従する。 */
export function useBookSize(): BookSize {
  const [size, setSize] = useState(() => bookSizeFor(window.innerWidth, window.innerHeight));
  useEffect(() => {
    const onResize = () =>
      setSize((prev) => {
        const next = bookSizeFor(window.innerWidth, window.innerHeight);
        const same =
          prev.pageWidth === next.pageWidth && prev.pageHeight === next.pageHeight && prev.single === next.single;
        return same ? prev : next;
      });
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, []);
  return size;
}
