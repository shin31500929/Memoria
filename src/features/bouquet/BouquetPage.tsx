import { useRef } from "react";

type BouquetPageProps = {
  pageNumber: number;
  imageUrl: string;
  rendering: boolean;
  photoCount: number;
  /** アップロード中の進み具合（例：「3/8」）。アップロード中でなければ空。 */
  uploading: string;
  canUpload: boolean;
  /** 花束全体にあと何枚入るか。 */
  albumRemaining: number;
  /** 自分があと何枚追加できるか。 */
  myRemaining: number;
  onSelectPhotos: (files: File[]) => void;
  onDownload: () => void;
};

/** 最終ページ：参加者全員の写真で束ねた花束。 */
function BouquetPage({
  pageNumber,
  imageUrl,
  rendering,
  photoCount,
  uploading,
  canUpload,
  albumRemaining,
  myRemaining,
  onSelectPhotos,
  onDownload,
}: BouquetPageProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  return (
    <div className="album-leaf-inner bouquet-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>
      <span className="section-label">A BOUQUET FROM EVERYONE</span>

      <div className="bouquet-image">
        {imageUrl ? (
          <img src={imageUrl} alt={`${photoCount}枚の写真でできた花束`} />
        ) : (
          <span className="bouquet-loading">{rendering ? "花束をつくっています…" : ""}</span>
        )}
      </div>

      <div className="bouquet-actions">
        <button
          type="button"
          className="bouquet-button primary"
          disabled={!canUpload || uploading !== ""}
          onClick={() => inputRef.current?.click()}
        >
          {uploading ? `追加しています… ${uploading}` : "写真を追加"}
        </button>
        <button type="button" className="bouquet-button" disabled={!imageUrl} onClick={onDownload}>
          画像を保存
        </button>
        <input
          ref={inputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          multiple
          hidden
          onChange={(e) => {
            const files = Array.from(e.target.files ?? []);
            e.target.value = "";
            if (files.length > 0) onSelectPhotos(files);
          }}
        />
      </div>
      <p className="bouquet-remaining">
        {albumRemaining <= 0
          ? "花束がいっぱいです（100枚）。ホストが写真を外すと、また追加できます。"
          : myRemaining <= 0
            ? "あなたが追加できる写真は10枚までです。"
            : `花束にはあと${albumRemaining}枚、あなたはあと${Math.min(myRemaining, albumRemaining)}枚追加できます。`}
      </p>
    </div>
  );
}

export default BouquetPage;
