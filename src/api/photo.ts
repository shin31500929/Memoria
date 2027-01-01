/** 用途ごとの縮小・圧縮の設定。 */
export interface PhotoPreset {
  /** 長辺の最大ピクセル数。 */
  maxDimension: number;
  /** 圧縮品質（0〜1）。 */
  quality: number;
}

/** 思い出ページの写真。見開きいっぱいに表示されるので少し大きめに残す。 */
export const MEMORY_PHOTO: PhotoPreset = { maxDimension: 1600, quality: 0.82 };

/** コラージュの写真。1ページに複数枚並ぶので、思い出の写真より少し小さくする。 */
export const COLLAGE_PHOTO: PhotoPreset = { maxDimension: 1280, quality: 0.8 };

/** 花束の写真。小さく並ぶだけなので小さめに縮小する。 */
export const BOUQUET_PHOTO: PhotoPreset = { maxDimension: 1024, quality: 0.8 };

/**
 * 写真を縮小・圧縮してから返す。スマートフォンの大きな写真でも通信量と保存容量を抑え、
 * EXIFの向き情報を反映した状態で保存する（位置情報などのメタデータも除去される）。
 * WebPで書き出せるブラウザではWebP（同じ画質でJPEGより小さい）、それ以外はJPEGにする。
 */
export async function preparePhoto(file: File, preset: PhotoPreset = MEMORY_PHOTO): Promise<Blob> {
  if (!file.type.startsWith("image/")) {
    throw new Error("画像ファイルを選んでください。");
  }
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  } catch {
    throw new Error("この画像は読み込めませんでした。JPEG・PNG・WebP形式の画像を選んでください。");
  }
  const scale = Math.min(1, preset.maxDimension / Math.max(bitmap.width, bitmap.height));
  const width = Math.max(1, Math.round(bitmap.width * scale));
  const height = Math.max(1, Math.round(bitmap.height * scale));

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    bitmap.close();
    throw new Error("画像を処理できませんでした。");
  }
  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, width, height);
  ctx.imageSmoothingEnabled = true;
  ctx.imageSmoothingQuality = "high";
  ctx.drawImage(bitmap, 0, 0, width, height);
  bitmap.close();

  // WebPに対応していないブラウザ（Safariなど）はPNGで返してくるので、その場合はJPEGにする。
  const webp = await toBlob(canvas, "image/webp", preset.quality);
  const jpeg = webp?.type === "image/webp" ? null : await toBlob(canvas, "image/jpeg", preset.quality);
  const blob = webp?.type === "image/webp" ? webp : jpeg;
  canvas.width = 0;
  canvas.height = 0;
  if (!blob) {
    throw new Error("画像を処理できませんでした。");
  }
  return blob;
}

function toBlob(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality));
}
