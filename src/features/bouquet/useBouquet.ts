import { useEffect, useRef, useState } from "react";
import type { BouquetPhoto } from "../../api/types";
import { drawBouquet, loadImage } from "./composeBouquet";

/** 花束画像を合成し、表示用のURLとダウンロード関数を返す。 */
export function useBouquet(photos: BouquetPhoto[], title: string) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const [imageUrl, setImageUrl] = useState<string>("");
  const [rendering, setRendering] = useState(true);
  const key = photos.map((p) => p.id).join(",");

  useEffect(() => {
    let cancelled = false;
    let objectUrl = "";
    setRendering(true);
    void (async () => {
      const images = await Promise.all(photos.map((p) => loadImage(p.photoUrl)));
      if (cancelled) return;
      const canvas = canvasRef.current ?? document.createElement("canvas");
      canvasRef.current = canvas;
      drawBouquet(canvas, images, { title, photoCount: photos.length });
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/png"));
      if (cancelled || !blob) return;
      objectUrl = URL.createObjectURL(blob);
      setImageUrl(objectUrl);
      setRendering(false);
    })();
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
    // 写真の並び（IDの列）とタイトルが変わったときだけ合成し直す。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, title]);

  const download = () => {
    if (!imageUrl) return;
    const a = document.createElement("a");
    a.href = imageUrl;
    a.download = `${title || "memoria"}-bouquet.png`.replace(/[\\/:*?"<>|]/g, "_");
    document.body.appendChild(a);
    a.click();
    a.remove();
  };

  return { imageUrl, rendering, download };
}
