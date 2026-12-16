import { useRef } from "react";

type BouquetPageProps = {
  pageNumber: number;
  imageUrl: string;
  rendering: boolean;
  photoCount: number;
  uploading: boolean;
  canUpload: boolean;
  onSelectPhoto: (file: File) => void;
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
  onSelectPhoto,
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
          disabled={!canUpload || uploading}
          onClick={() => inputRef.current?.click()}
        >
          {uploading ? "追加しています…" : "写真を追加"}
        </button>
        <button type="button" className="bouquet-button" disabled={!imageUrl} onClick={onDownload}>
          画像を保存
        </button>
        <input
          ref={inputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          hidden
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) onSelectPhoto(file);
          }}
        />
      </div>
    </div>
  );
}

export default BouquetPage;
