import { forwardRef } from "react";
import type { AlbumDetail } from "../../api/types";
import { BackCoverPage, CoverPage, IntroductionPage, ThanksPage, yearRange } from "../album/BookPages";
import { MAX_BOUQUET_PHOTOS } from "../bouquet/composeBouquet";
import MemoryPage from "../gallery/MemoryPage";
import PhotoGalleryPage, { galleryPages } from "../gallery/PhotoGalleryPage";

type AlbumPdfSheetProps = {
  detail: AlbumDetail;
  bouquetImageUrl: string;
};

/**
 * PDF に書き出すためのページ一覧。画面の外に描画し、1ページずつ画像にして PDF にする。
 * 本の画面ではカードをタップして読むメッセージは、PDF では1通ずつ手紙のページにする。
 */
const AlbumPdfSheet = forwardRef<HTMLDivElement, AlbumPdfSheetProps>(function AlbumPdfSheet(
  { detail, bouquetImageUrl },
  ref,
) {
  const { album, memories, messages } = detail;
  const firstMemoryPage = 2;
  const firstMessagePage = firstMemoryPage + memories.length;
  const bouquetPage = firstMessagePage + messages.length;
  const extraPages = galleryPages(detail.bouquet.slice(MAX_BOUQUET_PHOTOS));

  return (
    <div className="pdf-sheet" ref={ref} aria-hidden="true">
      <div className="album-leaf pdf-page">
        <CoverPage title={album.title} years={yearRange(detail)} />
      </div>
      <div className="album-leaf pdf-page">
        <IntroductionPage description={album.description} />
      </div>
      {memories.map((memory, index) => (
        <div className="album-leaf pdf-page" key={memory.id}>
          <MemoryPage memory={memory} pageNumber={firstMemoryPage + index} />
        </div>
      ))}
      {messages.map((message, index) => (
        <div className="album-leaf pdf-page" key={message.id}>
          <div className="album-leaf-inner messages-content">
            <span className="page-number">{String(firstMessagePage + index).padStart(2, "0")}</span>
            <span className="section-label">WORDS FROM EVERYONE</span>
            <div className="letter">
              <span className="letter-recipient">TO {message.recipientName.toUpperCase()},</span>
              <p className="letter-content">{message.content}</p>
              <span className="message-sender">FROM {message.senderName.toUpperCase()}</span>
            </div>
          </div>
        </div>
      ))}
      <div className="album-leaf pdf-page">
        <div className="album-leaf-inner bouquet-content">
          <span className="page-number">{String(bouquetPage).padStart(2, "0")}</span>
          <span className="section-label">A BOUQUET FROM EVERYONE</span>
          <div className="bouquet-image">{bouquetImageUrl && <img src={bouquetImageUrl} alt="" />}</div>
        </div>
      </div>
      {extraPages.map((photos, index) => (
        <div className="album-leaf pdf-page" key={photos[0].id}>
          <PhotoGalleryPage photos={photos} pageNumber={bouquetPage + 1 + index} />
        </div>
      ))}
      <div className="album-leaf pdf-page">
        <ThanksPage pageNumber={bouquetPage + 1 + extraPages.length} />
      </div>
      <div className="album-leaf pdf-page">
        <BackCoverPage />
      </div>
    </div>
  );
});

export default AlbumPdfSheet;
