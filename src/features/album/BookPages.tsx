import type { AlbumDetail } from "../../api/types";
import { AsteriskMark } from "../../components/Marks";

/** 思い出の日付から「2024 — 2026」のような年の範囲をつくる。 */
// eslint-disable-next-line react-refresh/only-export-components
export function yearRange(detail: AlbumDetail): string {
  const years = detail.memories.map((m) => Number(m.date.slice(0, 4))).filter(Boolean);
  if (years.length === 0) {
    return String(new Date(detail.album.createdAt).getFullYear());
  }
  const min = Math.min(...years);
  const max = Math.max(...years);
  return min === max ? String(min) : `${min} — ${max}`;
}

/** 表紙。 */
export function CoverPage({ title, years }: { title: string; years: string }) {
  return (
    <div className="album-leaf-inner cover">
      <span className="cover-small">A COLLECTION OF</span>
      <h2>{title}</h2>
      <div className="cover-decoration">
        <AsteriskMark />
      </div>
      <p>OUR PRECIOUS DAYS</p>
      <span className="cover-year">{years}</span>
    </div>
  );
}

/** はじめのページ。 */
export function IntroductionPage({ description }: { description: string }) {
  return (
    <div className="album-leaf-inner introduction">
      <span className="page-number">01</span>
      <span className="section-label">INTRODUCTION</span>
      <h2>
        To the days
        <br />
        we shared.
      </h2>
      <div className="small-divider" />
      {description ? (
        <p className="introduction-text">{description}</p>
      ) : (
        <>
          <p>
            何気ない日常も、
            <br />
            かけがえのない時間も。
          </p>
          <p>
            ここに残したのは、
            <br />
            私たちが一緒に過ごした証。
          </p>
        </>
      )}
      <span className="page-footer">WITH LOVE, ALWAYS.</span>
    </div>
  );
}

/** SPECIAL THANKS のページ。 */
export function ThanksPage({ pageNumber }: { pageNumber: number }) {
  return (
    <div className="album-leaf-inner thanks-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>
      <span className="section-label">SPECIAL THANKS</span>
      <div className="thanks-symbol">
        <AsteriskMark />
      </div>
      <h2>Thank you.</h2>
      <p>
        出会ってくれてありがとう。
        <br />
        一緒に歩んでくれてありがとう。
      </p>
      <p>
        これから先も、
        <br />
        それぞれの場所で輝けますように。
      </p>
      <span className="thanks-footer">OUR STORY CONTINUES.</span>
    </div>
  );
}

/** 裏表紙。 */
export function BackCoverPage() {
  return (
    <div className="album-leaf-inner back-cover">
      <div className="back-cover-decoration">
        <AsteriskMark />
      </div>
      <p>THE END OF THIS BOOK</p>
      <h2>
        Forever
        <br />
        in our hearts.
      </h2>
      <span>MEMORIA</span>
    </div>
  );
}
