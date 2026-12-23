import type { BouquetPhoto } from "../../api/types";
import BouquetStage from "./BouquetStage";
import { BOUQUET_SLOTS } from "./composeBouquet";
import type { useBouquet } from "./useBouquet";

type BouquetPageProps = {
  pageNumber: number;
  bouquet: ReturnType<typeof useBouquet>;
  /** 花束に追加された写真（追加された順）。 */
  photos: BouquetPhoto[];
  /** 自分があと何枚追加できるか。 */
  myRemaining: number;
  onOpenPicker: () => void;
};

/** 最終ページ：参加者全員の写真で束ねた花束。写真をタップすると、順番待ちの写真と入れ替わる。 */
function BouquetPage({ pageNumber, bouquet, photos, myRemaining, onOpenPicker }: BouquetPageProps) {
  const canPull = bouquet.waiting > 0;

  return (
    <div className="album-leaf-inner bouquet-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>
      <span className="section-label">A BOUQUET FROM EVERYONE</span>

      <div className="bouquet-image">
        {bouquet.rendering ? (
          <span className="bouquet-loading">花束をつくっています…</span>
        ) : (
          <BouquetStage
            baseUrl={bouquet.baseUrl}
            frontUrl={bouquet.frontUrl}
            slots={bouquet.slots}
            photos={photos}
            canPull={canPull}
            onPull={bouquet.pull}
          />
        )}
      </div>

      <div className="bouquet-actions">
        <button type="button" className="bouquet-button primary" onClick={onOpenPicker}>
          画像を選択
        </button>
        <button type="button" className="bouquet-button" disabled={!bouquet.imageUrl} onClick={bouquet.download}>
          画像を保存
        </button>
      </div>
      <p className="bouquet-remaining">
        {canPull
          ? `花束には${BOUQUET_SLOTS}枚まで咲きます。写真をタップすると、待っている写真（あと${bouquet.waiting}枚）と入れ替わります。`
          : photos.length < BOUQUET_SLOTS
            ? `花束にはあと${BOUQUET_SLOTS - photos.length}枚咲きます。`
            : `花束は${BOUQUET_SLOTS}枚でいっぱいです。これから追加する写真は、花を抜くと順番に咲きます。`}
        {myRemaining > 0 ? `あなたはあと${myRemaining}枚追加できます。` : "あなたが追加できる写真は10枚までです。"}
      </p>
    </div>
  );
}

export default BouquetPage;
