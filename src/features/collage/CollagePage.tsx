import type { CollageLayout } from "../../api/types";
import { formatDate } from "../gallery/formatDate";
import { collageFrames } from "./collageLayout";

type CollagePageProps = {
  title: string;
  date: string;
  description: string;
  layout: CollageLayout;
  photoUrls: string[];
  pageNumber: number;
};

/** 複数の写真を1ページに並べたコラージュ。編集画面のプレビューにも同じものを使う。 */
function CollagePage({ title, date, description, layout, photoUrls, pageNumber }: CollagePageProps) {
  const frames = collageFrames(layout, photoUrls.length);
  return (
    <div className="album-leaf-inner memory-content collage-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>

      <span className="section-label">OUR MEMORIES · {formatDate(date)}</span>

      <h2>{title}</h2>

      <div className="collage" data-layout={layout}>
        {frames.map((f, i) => (
          <div
            // 写真を入れ替えても枠の位置は変わらないので、枠の番号をキーにする。
            key={i}
            className="collage-frame"
            style={{
              left: `${f.x}%`,
              top: `${f.y}%`,
              width: `${f.width}%`,
              height: `${f.height}%`,
              transform: f.rotate ? `rotate(${f.rotate}deg)` : undefined,
            }}
          >
            <img src={photoUrls[i]} alt={`${title}（${i + 1}枚目）`} />
          </div>
        ))}
      </div>

      {description && <p className="memory-description">{description}</p>}
    </div>
  );
}

export default CollagePage;
