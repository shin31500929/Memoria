import { useRef } from "react";
import { MAX_BOUQUET_PHOTOS } from "./composeBouquet";

type BouquetPageProps = {
  pageNumber: number;
  imageUrl: string;
  rendering: boolean;
  photoCount: number;
  /** アップロード中の進み具合（例：「3/8」）。アップロード中でなければ空。 */
  uploading: string;
  canUpload: boolean;
  /** 花束に追加された写真の総数（100枚を超えた分は次のページに並ぶ）。 */
  totalPhotos: number;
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
  totalPhotos,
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
        {myRemaining <= 0
          ? "あなたが追加できる写真は10枚までです。"
          : totalPhotos >= MAX_BOUQUET_PHOTOS
            ? `花束は${MAX_BOUQUET_PHOTOS}枚でいっぱいです。これから追加する写真は、次のページに並びます（あなたはあと${myRemaining}枚）。`
            : `花束にはあと${MAX_BOUQUET_PHOTOS - totalPhotos}枚入ります。あなたはあと${myRemaining}枚追加できます。`}
      </p>
    </div>
  );
}

export default BouquetPage;
