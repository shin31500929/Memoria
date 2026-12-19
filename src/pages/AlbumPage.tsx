import HTMLFlipBook, { type FlipBookHandle } from "@gullabs/react-flipbook";
import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import "./AlbumPage.css";

import { addBouquetPhoto, deleteBouquetPhoto, getAlbum, leaveAlbum, updateMyDisplayName } from "../api/albums";
import { ApiError, errorMessage } from "../api/client";
import { preparePhoto } from "../api/photo";
import type { AlbumDetail, Message } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";
import { BackCoverPage, CoverPage, IntroductionPage, ThanksPage, yearRange } from "../features/album/BookPages";
import BouquetPage from "../features/bouquet/BouquetPage";
import { MAX_BOUQUET_UPLOADS } from "../features/bouquet/composeBouquet";
import { useBouquet } from "../features/bouquet/useBouquet";
import MemoryPage from "../features/gallery/MemoryPage";
import MessageCardsPage, { MESSAGE_CARDS_PER_PAGE } from "../features/messages/MessageCardsPage";
import MessageDialog from "../features/messages/MessageDialog";
import AlbumPdfSheet from "../features/pdf/AlbumPdfSheet";
import { exportAlbumPdf } from "../features/pdf/exportAlbumPdf";

type BookShift = "none" | "cover" | "back-cover";

/** 見開き表示で1ページだけ（表紙か裏表紙）が見えているなら、その向きに本をずらす。 */
function shiftFor(orientation: string, shown: number[]): BookShift {
  if (orientation !== "landscape" || shown.length !== 1) return "none";
  return shown[0] === 0 ? "cover" : "back-cover";
}

/** いまの見開きから1回めくった先で、本をどちらへずらすか。 */
function shiftAfterTurn(
  orientation: string,
  shown: number[],
  pageCount: number,
  direction: "next" | "prev",
): BookShift {
  if (orientation !== "landscape" || shown.length !== 2) return "none";
  // 最後の見開きの次は裏表紙だけ、最初の見開きの前は表紙だけになる。
  if (direction === "next") return shown[1] === pageCount - 2 ? "back-cover" : "none";
  return shown[0] === 1 ? "cover" : "none";
}

/** 1人が花束に追加できる写真の上限（バックエンドと同じ値）。 */
const MAX_BOUQUET_PER_VIEWER = 10;

function AlbumPage() {
  const { albumId = "" } = useParams();
  const navigate = useNavigate();
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const [error, setError] = useState("");
  // アップロード中の進み具合（例：「3/8」）。空ならアップロードしていない。
  const [uploading, setUploading] = useState("");
  const [notice, setNotice] = useState("");
  const { viewer } = useAuth();
  // 見開き表示で表紙・裏表紙だけが見えているときは、本を中央へずらす。
  // めくっている間に React の再描画が起きると本が作り直されるため、クラスは DOM に直接付ける。
  const bookRef = useRef<FlipBookHandle>(null);
  const shiftRef = useRef<HTMLDivElement>(null);
  const applyShift = useCallback((shift: BookShift) => {
    const el = shiftRef.current;
    if (el && el.dataset.shift !== shift) el.dataset.shift = shift;
  }, []);
  const syncShift = useCallback(() => {
    const engine = bookRef.current?.pageFlip();
    if (engine) applyShift(shiftFor(engine.getOrientation(), engine.getVisiblePages()));
  }, [applyShift]);
  // めくり始めた時点で行き先に合わせてずらし始め、めくり終わりと同時に中央へ収まるようにする。
  const onTurnProgress = useCallback(
    ({ direction }: { direction: "next" | "prev" }) => {
      const engine = bookRef.current?.pageFlip();
      if (engine) {
        applyShift(shiftAfterTurn(engine.getOrientation(), engine.getVisiblePages(), engine.getPageCount(), direction));
      }
    },
    [applyShift],
  );
  const [openMessage, setOpenMessage] = useState<Message | null>(null);
  const closeMessage = useCallback(() => setOpenMessage(null), []);

  const load = useCallback(async () => {
    try {
      setDetail(await getAlbum(albumId));
    } catch (err) {
      setError(errorMessage(err));
    }
  }, [albumId]);

  useEffect(() => {
    void load();
  }, [load]);

  // 花束には60枚まで表示し、残りは順番待ち（花を抜くと入れ替わる）。
  const bouquet = useBouquet(detail?.bouquet ?? [], detail?.album.title ?? "");

  // PDF 書き出し：ボタンを押すと画面の外に全ページを描画し、描画後に PDF にする。
  const [exporting, setExporting] = useState(false);
  const pdfSheetRef = useRef<HTMLDivElement>(null);
  const albumTitle = detail?.album.title ?? "memoria";
  useEffect(() => {
    if (!exporting || !pdfSheetRef.current) return;
    const root = pdfSheetRef.current;
    void (async () => {
      try {
        await exportAlbumPdf(root, `${albumTitle}.pdf`);
      } catch {
        setNotice("PDFを作成できませんでした。時間をおいて再度お試しください。");
      } finally {
        setExporting(false);
      }
    })();
  }, [exporting, albumTitle]);

  /** 選んだ写真を1枚ずつ花束に追加する。上限を超える分は追加しない。 */
  const addPhotos = async (files: File[]) => {
    if (!detail) return;
    setNotice("");
    const mine = detail.bouquet.filter((p) => p.uploadedBy.id === viewer?.id).length;
    const room = Math.max(0, Math.min(MAX_BOUQUET_PER_VIEWER - mine, MAX_BOUQUET_UPLOADS - detail.bouquet.length));
    const targets = files.slice(0, room);
    let added = 0;
    let error = "";
    for (const [i, file] of targets.entries()) {
      setUploading(`${i + 1}/${targets.length}`);
      try {
        const photo = await addBouquetPhoto(albumId, await preparePhoto(file));
        setDetail((d) => (d ? { ...d, bouquet: [...d.bouquet, photo] } : d));
        added++;
      } catch (err) {
        error = err instanceof ApiError || !(err instanceof Error) ? errorMessage(err) : err.message;
        if (err instanceof ApiError && err.code === "LIMIT_EXCEEDED") break;
      }
    }
    setUploading("");
    const skipped = files.length - added;
    const parts = [];
    if (added > 0) parts.push(`花束に写真を${added}枚追加しました。`);
    if (files.length > targets.length) parts.push(`上限のため${files.length - targets.length}枚は追加できませんでした。`);
    else if (skipped > 0 && error) parts.push(`${skipped}枚は追加できませんでした（${error}）`);
    setNotice(parts.join(""));
  };

  const removePhoto = async (photoId: string) => {
    if (!window.confirm("この写真を花束から外しますか？")) return;
    try {
      await deleteBouquetPhoto(albumId, photoId);
      setDetail((d) => (d ? { ...d, bouquet: d.bouquet.filter((p) => p.id !== photoId) } : d));
    } catch (err) {
      setNotice(errorMessage(err));
    }
  };

  const renameMe = async () => {
    if (!detail) return;
    const name = window.prompt(
      "このアルバムでのあなたの名前（空にするとアカウントのユーザー名になります）",
      detail.album.displayName,
    );
    if (name === null) return;
    try {
      const album = await updateMyDisplayName(albumId, name.trim());
      setDetail((d) => (d ? { ...d, album } : d));
    } catch (err) {
      setNotice(errorMessage(err));
    }
  };

  const leave = async () => {
    if (!window.confirm("このプロジェクトから退出しますか？再度参加するには招待コードが必要です。")) return;
    try {
      await leaveAlbum(albumId);
      navigate("/albums", { replace: true });
    } catch (err) {
      setNotice(errorMessage(err));
    }
  };

  if (error) {
    return (
      <main className="app-page">
        <SiteHeader />
        <section className="panel narrow">
          <p className="form-error">{error}</p>
          <Link to="/albums" className="text-button">
            マイプロジェクトへ戻る
          </Link>
        </section>
      </main>
    );
  }
  if (!detail) {
    return <div className="page-loading">読み込み中…</div>;
  }

  const { album, memories, messages } = detail;
  const isHost = album.role === "host";
  const firstMemoryPage = 2;
  const firstMessagePage = firstMemoryPage + memories.length;
  // メッセージは横長のカードにして、1ページに数枚ずつ並べる。
  const messagePages: Message[][] = [];
  for (let i = 0; i < messages.length; i += MESSAGE_CARDS_PER_PAGE) {
    messagePages.push(messages.slice(i, i + MESSAGE_CARDS_PER_PAGE));
  }
  const bouquetPage = firstMessagePage + messagePages.length;
  const specialThanksPage = bouquetPage + 1;
  // 表紙・はじめに・花束・お礼・裏表紙の5枚＋思い出＋メッセージ。合計が奇数だと最後の見開きが崩れる。
  const needsBlankLeaf = (5 + memories.length + messagePages.length) % 2 === 1;
  const myPhotoCount = detail.bouquet.filter((p) => p.uploadedBy.id === viewer?.id).length;

  return (
    <main className="album-page">
      <SiteHeader caption="OUR MEMORY ALBUM" />

      <section className="album-main">
        <div className="album-heading">
          <span className="album-eyebrow">
            {isHost ? "あなたがホストのプロジェクト" : `${album.hostName} さんのプロジェクト`}
          </span>
          <h1>{album.title}</h1>
          <div className="album-toolbar">
            <Link to="/albums" className="text-button">
              ← マイプロジェクト
            </Link>
            <button type="button" className="text-button" title="このアルバムでのあなたの名前" onClick={renameMe}>
              {album.displayName} として参加中
            </button>
            <button
              type="button"
              className="secondary-button small"
              disabled={exporting || bouquet.rendering}
              onClick={() => {
                setNotice("");
                setExporting(true);
              }}
            >
              {exporting ? "PDFを作成中…" : "PDFで保存"}
            </button>
            {isHost ? (
              <Link to={`/albums/${album.id}/edit`} className="secondary-button small">
                編集・招待
              </Link>
            ) : (
              <button type="button" className="text-button" onClick={leave}>
                退出する
              </button>
            )}
          </div>
        </div>

        <div className="book-area">
          <div className="book-shift" ref={shiftRef}>
            <HTMLFlipBook
              ref={bookRef}
              width={320}
              height={460}
              sizing="responsive"
              minWidth={280}
              maxWidth={640}
              minHeight={400}
              maxHeight={760}
              usePortrait={true}
              autoSize={true}
              hardCovers={true}
              flippingTime={1000}
              drawShadow={true}
              maxShadowOpacity={0.3}
              foldCornerOnHover={true}
              allowTouchScroll={false}
              controls="none"
              pageBackground="#f8f3e9"
              className="memory-book"
              onLoaded={syncShift}
              onPageChange={syncShift}
              onChangeOrientation={syncShift}
              onTurnProgress={onTurnProgress}
              onChangeState={({ state }) => {
                if (state === "read") syncShift();
              }}
            >
              {/* 1. 表紙 */}
              <div className="album-leaf">
                <CoverPage title={album.title} years={yearRange(detail)} />
              </div>

              {/* 2. Introduction */}
              <div className="album-leaf">
                <IntroductionPage description={album.description} />
              </div>

              {/* 3. Memories */}
              {memories.map((memory, index) => (
                <div className="album-leaf" key={memory.id}>
                  <MemoryPage memory={memory} pageNumber={firstMemoryPage + index} />
                </div>
              ))}

              {/* 4. Messages */}
              {messagePages.map((page, index) => (
                <div className="album-leaf" key={page[0].id}>
                  <MessageCardsPage messages={page} pageNumber={firstMessagePage + index} onOpen={setOpenMessage} />
                </div>
              ))}

              {/* 5. Bouquet（参加者全員の写真の花束） */}
              <div className="album-leaf">
                <BouquetPage
                  pageNumber={bouquetPage}
                  bouquet={bouquet}
                  photos={detail.bouquet}
                  uploading={uploading}
                  canUpload={myPhotoCount < MAX_BOUQUET_PER_VIEWER && detail.bouquet.length < MAX_BOUQUET_UPLOADS}
                  myRemaining={MAX_BOUQUET_PER_VIEWER - myPhotoCount}
                  onSelectPhotos={addPhotos}
                />
              </div>

              {/* 6. Special Thanks */}
              <div className="album-leaf">
                <ThanksPage pageNumber={specialThanksPage} />
              </div>

              {/* 見開きで裏表紙が1枚で閉じるよう、ページ数が奇数のときは白紙を1枚はさむ。 */}
              {needsBlankLeaf && (
                <div className="album-leaf">
                  <div className="album-leaf-inner blank-leaf" />
                </div>
              )}

              {/* 7. 裏表紙 */}
              <div className="album-leaf">
                <BackCoverPage />
              </div>
            </HTMLFlipBook>
          </div>
        </div>

        {exporting && <AlbumPdfSheet ref={pdfSheetRef} detail={detail} bouquetImageUrl={bouquet.imageUrl} />}

        {openMessage && <MessageDialog message={openMessage} onClose={closeMessage} />}

        {notice && <p className="album-notice">{notice}</p>}

        {detail.bouquet.length > 0 && (
          <section className="bouquet-manage">
            <h2>花束の写真（{detail.bouquet.length}枚）</h2>
            <ul>
              {detail.bouquet.map((p) => (
                <li key={p.id}>
                  <img src={p.photoUrl} alt={`${p.uploadedBy.username}さんの写真`} loading="lazy" />
                  <span>{p.uploadedBy.username}</span>
                  {p.canDelete && (
                    <button type="button" className="text-button" onClick={() => removePhoto(p.id)}>
                      外す
                    </button>
                  )}
                </li>
              ))}
            </ul>
          </section>
        )}
      </section>

      <footer className="album-footer">
        <span>MADE WITH MEMORIES</span>
        <span>MEMORIA</span>
      </footer>
    </main>
  );
}

export default AlbumPage;
