import type { BouquetPhoto } from "../../api/types";

/** 1ページに並べる写真の枚数（3列×4段）。 */
export const GALLERY_PHOTOS_PER_PAGE = 12;

type PhotoGalleryPageProps = {
  photos: BouquetPhoto[];
  pageNumber: number;
};

/** 花束に入りきらなかった写真（101枚目以降）を、アルバムのように並べるページ。 */
function PhotoGalleryPage({ photos, pageNumber }: PhotoGalleryPageProps) {
  return (
    <div className="album-leaf-inner gallery-content">
      <span className="page-number">{String(pageNumber).padStart(2, "0")}</span>
      <span className="section-label">MORE MEMORIES</span>
      <ul className="gallery-grid">
        {photos.map((p) => (
          <li key={p.id}>
            <img src={p.photoUrl} alt={`${p.uploadedBy.username}さんの写真`} loading="lazy" />
          </li>
        ))}
      </ul>
    </div>
  );
}

/** 花束に入らなかった写真を、ページごとに分ける。 */
// eslint-disable-next-line react-refresh/only-export-components
export function galleryPages(photos: BouquetPhoto[]): BouquetPhoto[][] {
  const pages: BouquetPhoto[][] = [];
  for (let i = 0; i < photos.length; i += GALLERY_PHOTOS_PER_PAGE) {
    pages.push(photos.slice(i, i + GALLERY_PHOTOS_PER_PAGE));
  }
  return pages;
}

export default PhotoGalleryPage;
