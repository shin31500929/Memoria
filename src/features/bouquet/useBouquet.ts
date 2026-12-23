import { useEffect, useRef, useState } from "react";
import type { BouquetPhoto } from "../../api/types";
import { emptyQueueState, pullFromQueue, syncQueue, type BouquetQueueState } from "./bouquetQueue";
import { drawBouquet, drawBouquetBase, drawBouquetFront, loadImage } from "./composeBouquet";

/** canvas に描いて、表示用の object URL にする。 */
async function renderToUrl(draw: (canvas: HTMLCanvasElement) => void): Promise<string> {
  const canvas = document.createElement("canvas");
  draw(canvas);
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/png"));
  return blob ? URL.createObjectURL(blob) : "";
}

/** object URL を差し替え、古い URL は解放する。 */
function useObjectUrl(): [string, (url: string) => void] {
  const [url, setUrl] = useState("");
  const current = useRef("");
  useEffect(() => () => {
    if (current.current) URL.revokeObjectURL(current.current);
  }, []);
  const replace = (next: string) => {
    if (current.current) URL.revokeObjectURL(current.current);
    current.current = next;
    setUrl(next);
  };
  return [url, replace];
}

/**
 * 花束の表示状態を管理する。60個のマスに写真を表示し、残りは順番待ちにする。
 * 花（写真）を抜くと、順番待ちの写真と入れ替わる。
 */
export function useBouquet(photos: BouquetPhoto[], title: string) {
  const ids = photos.map((p) => p.id).join(",");
  const [state, setState] = useState<BouquetQueueState>(() => syncQueue(emptyQueueState(), photos.map((p) => p.id)));
  const [syncedIds, setSyncedIds] = useState(ids);
  if (ids !== syncedIds) {
    // 写真が追加・削除されたら、表示中のマスと順番待ちを合わせ直す。
    setSyncedIds(ids);
    setState((s) => syncQueue(s, photos.map((p) => p.id)));
  }

  const [baseUrl, setBaseUrl] = useObjectUrl();
  const [frontUrl, setFrontUrl] = useObjectUrl();
  const [imageUrl, setImageUrl] = useObjectUrl();

  // 土台は「どのマスに写真があるか」が変わったときだけ描き直す。
  const occupiedKey = state.slots.map((id) => (id ? "1" : "0")).join("");
  useEffect(() => {
    let cancelled = false;
    const occupied = occupiedKey.split("").map((c) => c === "1");
    void renderToUrl((c) => drawBouquetBase(c, occupied)).then((url) => {
      if (cancelled) URL.revokeObjectURL(url);
      else setBaseUrl(url);
    });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [occupiedKey]);

  useEffect(() => {
    let cancelled = false;
    void renderToUrl((c) => drawBouquetFront(c, { title, photoCount: photos.length })).then((url) => {
      if (cancelled) URL.revokeObjectURL(url);
      else setFrontUrl(url);
    });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [title, photos.length]);

  // 保存・PDF 用の1枚絵。入れ替えが続いても描き直しすぎないよう、少し待ってから描く。
  // 画像を変更するとIDはそのままでURLだけが変わるため、URLも見る。
  const slotsKey = state.slots.join(",");
  const urls = photos.map((p) => p.photoUrl).join(",");
  useEffect(() => {
    let cancelled = false;
    const timer = setTimeout(async () => {
      const urlById = new Map(photos.map((p) => [p.id, p.photoUrl]));
      const images = await Promise.all(
        state.slots.map((id) => (id && urlById.has(id) ? loadImage(urlById.get(id) ?? "") : Promise.resolve(null))),
      );
      if (cancelled) return;
      const url = await renderToUrl((c) => drawBouquet(c, images, { title, photoCount: photos.length }));
      if (cancelled) URL.revokeObjectURL(url);
      else setImageUrl(url);
    }, 400);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slotsKey, ids, urls, title]);

  /** マス slot の花を抜き、順番待ちの写真と入れ替える。抜いた写真のIDを返す。 */
  const pull = (slot: number): string | null => {
    const out = state.slots[slot];
    if (!out) return null;
    setState((s) => pullFromQueue(s, slot));
    return out;
  };

  const download = () => {
    if (!imageUrl) return;
    const a = document.createElement("a");
    a.href = imageUrl;
    a.download = `${title || "memoria"}-bouquet.png`.replace(/[\\/:*?"<>|]/g, "_");
    document.body.appendChild(a);
    a.click();
    a.remove();
  };

  return {
    slots: state.slots,
    waiting: state.queue.length,
    baseUrl,
    frontUrl,
    imageUrl,
    rendering: !baseUrl || !frontUrl,
    pull,
    download,
  };
}
