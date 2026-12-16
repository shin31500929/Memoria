/** アップロード前に写真を縮小する長辺の最大ピクセル数。 */
const MAX_DIMENSION = 2048;

/**
 * 写真を縮小してJPEGに変換する。スマートフォンの大きな写真でも通信量を抑え、
 * EXIFの向き情報を反映した状態で保存する（位置情報などのメタデータも除去される）。
 */
export async function preparePhoto(file: File): Promise<Blob> {
  if (!file.type.startsWith("image/")) {
    throw new Error("画像ファイルを選んでください。");
  }
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  } catch {
    throw new Error("この画像は読み込めませんでした。JPEG・PNG・WebP形式の画像を選んでください。");
  }
  const scale = Math.min(1, MAX_DIMENSION / Math.max(bitmap.width, bitmap.height));
  const width = Math.round(bitmap.width * scale);
  const height = Math.round(bitmap.height * scale);

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw new Error("画像を処理できませんでした。");
  }
  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, width, height);
  ctx.drawImage(bitmap, 0, 0, width, height);
  bitmap.close();

  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.88));
  if (!blob) {
    throw new Error("画像を処理できませんでした。");
  }
  return blob;
}
