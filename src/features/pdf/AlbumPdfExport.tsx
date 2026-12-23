import { useEffect, useRef, useState } from "react";
import { getAlbum } from "../../api/albums";
import { errorMessage } from "../../api/client";
import type { AlbumDetail } from "../../api/types";
import { useBouquet } from "../bouquet/useBouquet";
import AlbumPdfSheet from "./AlbumPdfSheet";
import { exportAlbumPdf } from "./exportAlbumPdf";

type AlbumPdfExportProps = {
  albumId: string;
  /** 終わったら呼ばれる。失敗した場合はエラーメッセージが入る。 */
  onDone: (error: string) => void;
};

/** アルバムを開かずに PDF で保存する。表示すると内容を読み込み、書き出しが終わると onDone を呼ぶ。 */
function AlbumPdfExport({ albumId, onDone }: AlbumPdfExportProps) {
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const doneRef = useRef(onDone);
  useEffect(() => {
    doneRef.current = onDone;
  }, [onDone]);

  useEffect(() => {
    let cancelled = false;
    getAlbum(albumId)
      .then((d) => {
        if (!cancelled) setDetail(d);
      })
      .catch((err) => {
        if (!cancelled) doneRef.current(errorMessage(err));
      });
    return () => {
      cancelled = true;
    };
  }, [albumId]);

  return detail && <PdfRenderer detail={detail} onDone={(error) => doneRef.current(error)} />;
}

function PdfRenderer({ detail, onDone }: { detail: AlbumDetail; onDone: (error: string) => void }) {
  const { imageUrl } = useBouquet(detail.bouquet, detail.album.title);
  const sheetRef = useRef<HTMLDivElement>(null);
  const startedRef = useRef(false);

  // 花束の絵ができてから、画面の外に描画した全ページを PDF にする。
  useEffect(() => {
    if (!imageUrl || !sheetRef.current || startedRef.current) return;
    startedRef.current = true;
    exportAlbumPdf(sheetRef.current, `${detail.album.title}.pdf`)
      .then(() => onDone(""))
      .catch(() => onDone("PDFを作成できませんでした。時間をおいて再度お試しください。"));
  }, [imageUrl, detail, onDone]);

  return imageUrl ? <AlbumPdfSheet ref={sheetRef} detail={detail} bouquetImageUrl={imageUrl} /> : null;
}

export default AlbumPdfExport;
