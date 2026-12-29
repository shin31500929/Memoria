import HTMLFlipBook, { type FlipBookHandle } from "@gullabs/react-flipbook";
import { useCallback, useEffect, useRef, useState, type MouseEvent, type PointerEvent } from "react";
import { Link, useParams } from "react-router-dom";
import "./AlbumPage.css";

import { addBouquetPhoto, deleteBouquetPhoto, getAlbum, replaceBouquetPhoto } from "../api/albums";
import { ApiError, errorMessage } from "../api/client";
import { BOUQUET_PHOTO, preparePhoto } from "../api/photo";
import type { AlbumDetail, Message } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";
import { BackCoverPage, CoverPage, IntroductionPage, ThanksPage, yearRange } from "../features/album/BookPages";
import { useBookSize } from "../features/album/bookSize";
import BouquetPage from "../features/bouquet/BouquetPage";
import BouquetPicker from "../features/bouquet/BouquetPicker";
import { MAX_BOUQUET_UPLOADS } from "../features/bouquet/composeBouquet";
import { useBouquet } from "../features/bouquet/useBouquet";
import MemoryPage from "../features/gallery/MemoryPage";
import MessageCardsPage, { MESSAGE_CARDS_PER_PAGE } from "../features/messages/MessageCardsPage";
import MessageDialog from "../features/messages/MessageDialog";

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

/** 押してから離すまでにこれ以上（px）動いたら、タップではなくスワイプ・ドラッグとみなす。 */
const TAP_TOLERANCE = 10;

/** 前のタップからこの時間（ミリ秒）以内のタップは、連続タップとみなす。 */
const DOUBLE_TAP_MS = 350;

/** 連続タップで下ろしたボタンを表示しておく時間（ミリ秒）。 */
const MENU_VISIBLE_MS = 5000;

/** 本のライブラリ側のスワイプ・ドラッグ操作は使わない（毎回新しい配列を渡さないよう定数にする）。 */
const NO_POINTER_INPUT: [] = [];

function AlbumPage() {
  const { albumId = "" } = useParams();
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const [error, setError] = useState("");
  // 花束の画像を処理しているときの表示（例：「追加しています… 3/8」）。空なら処理していない。
  const [uploading, setUploading] = useState("");
  const [notice, setNotice] = useState("");
  const [pickerOpen, setPickerOpen] = useState(false);
  const closePicker = useCallback(() => setPickerOpen(false), []);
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

  const { pageWidth, pageHeight, single } = useBookSize();

  // 花束には60枚まで表示し、残りは順番待ち（花を抜くと入れ替わる）。
  const bouquet = useBouquet(detail?.bouquet ?? [], detail?.album.title ?? "");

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
      setUploading(`追加しています… ${i + 1}/${targets.length}`);
      try {
        const photo = await addBouquetPhoto(albumId, await preparePhoto(file, BOUQUET_PHOTO));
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
    if (added > 0) parts.push(`花束に画像を${added}枚追加しました。`);
    if (files.length > targets.length) parts.push(`上限のため${files.length - targets.length}枚は追加できませんでした。`);
    else if (skipped > 0 && error) parts.push(`${skipped}枚は追加できませんでした（${error}）`);
    setNotice(parts.join(""));
  };

  /** 自分の画像を別の画像に変更する。花束の中の位置は変わらない。 */
  const replacePhoto = async (photoId: string, file: File) => {
    setNotice("");
    setUploading("変更しています…");
    try {
      const photo = await replaceBouquetPhoto(albumId, photoId, await preparePhoto(file, BOUQUET_PHOTO));
      setDetail((d) => (d ? { ...d, bouquet: d.bouquet.map((p) => (p.id === photoId ? photo : p)) } : d));
      setNotice("画像を変更しました。");
    } catch (err) {
      setNotice(err instanceof ApiError || !(err instanceof Error) ? errorMessage(err) : err.message);
    } finally {
      setUploading("");
    }
  };

  const removePhoto = async (photoId: string) => {
    if (!window.confirm("この画像を花束から外しますか？")) return;
    setNotice("");
    try {
      await deleteBouquetPhoto(albumId, photoId);
      setDetail((d) => (d ? { ...d, bouquet: d.bouquet.filter((p) => p.id !== photoId) } : d));
      setNotice("画像を花束から外しました。");
    } catch (err) {
      setNotice(errorMessage(err));
    }
  };

  // 連続タップで上から下りてくる「ライブラリに戻る」ボタン。ページをめくるか5秒たつと上がって隠れる。
  // めくっている途中に再描画すると本が作り直されるため、表示の切り替えは DOM に直接行う。
  const menuRef = useRef<HTMLDivElement>(null);
  const menuTimerRef = useRef<number | undefined>(undefined);
  const hideMenu = useCallback(() => {
    window.clearTimeout(menuTimerRef.current);
    if (menuRef.current) menuRef.current.dataset.open = "false";
  }, []);
  const showMenu = useCallback(() => {
    window.clearTimeout(menuTimerRef.current);
    if (menuRef.current) menuRef.current.dataset.open = "true";
    menuTimerRef.current = window.setTimeout(hideMenu, MENU_VISIBLE_MS);
  }, [hideMenu]);
  useEffect(() => () => window.clearTimeout(menuTimerRef.current), []);

  const turnPage = useCallback(
    (direction: "next" | "prev") => {
      const book = bookRef.current;
      const turned = direction === "next" ? book?.flipNext() : book?.flipPrev();
      if (turned) hideMenu();
    },
    [hideMenu],
  );

  // 矢印キー：→ で次へ、← で前へ。本を選択していなくても使えるよう、画面全体で受け取る。
  const dialogOpen = openMessage !== null || pickerOpen;
  useEffect(() => {
    if (dialogOpen) return;
    const onKey = (e: KeyboardEvent) => {
      // Alt/⌘ + ← はブラウザの「戻る」なので、そのままにする。
      if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
      if (e.key === "ArrowRight") turnPage("next");
      else if (e.key === "ArrowLeft") turnPage("prev");
      else return;
      e.preventDefault();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [dialogOpen, turnPage]);

  // スワイプ・ドラッグではめくらず、タップでめくる。画面の右側で次へ、左側で前へ（表紙はどこでも次へ、裏表紙はどこでも前へ）。
  // アルバムのどこでも、続けて2回タップすると「ライブラリに戻る」ボタンを下ろす。
  // 1回目のタップはいつも通り動かし（ページをめくる・手紙を開くなど）、2回目は元の動作を止める。
  const lastTapRef = useRef(-Infinity);
  const onAnyClickCapture = (e: MouseEvent<HTMLElement>) => {
    const target = e.target as Element;
    const consecutive = e.timeStamp - lastTapRef.current < DOUBLE_TAP_MS;
    // 連続タップの1回目として数えるのは本の上のタップだけ（開いた手紙や画像の選択画面の中は数えない）。
    lastTapRef.current = target.closest(".album-main") ? e.timeStamp : -Infinity;
    if (!consecutive || target.closest(".album-menu")) return;
    showMenu();
    // 花束の写真は続けて抜けるように、ボタンを出すだけで動作は止めない。
    if (target.closest(".bouquet-photo.pullable")) return;
    e.preventDefault();
    e.stopPropagation();
    // 1回目のタップで開いた手紙や画面は閉じる。
    setOpenMessage(null);
    setPickerOpen(false);
  };
  const pressRef = useRef<{ x: number; y: number } | null>(null);
  const onBookPointerDown = (e: PointerEvent) => {
    pressRef.current = { x: e.clientX, y: e.clientY };
  };
  const onBookClick = (e: MouseEvent<HTMLElement>) => {
    const press = pressRef.current;
    pressRef.current = null;
    const engine = bookRef.current?.pageFlip();
    if (!press || !engine) return;
    if (Math.hypot(e.clientX - press.x, e.clientY - press.y) > TAP_TOLERANCE) return;
    // メッセージカードや花束のボタンは、めくらずにそのまま動かす。
    if ((e.target as Element).closest("button, a, input")) return;
    const shown = engine.getVisiblePages();
    const rect = e.currentTarget.getBoundingClientRect();
    const onRight = e.clientX >= rect.left + rect.width / 2;
    if (shown.includes(0)) turnPage("next");
    else if (shown.includes(engine.getPageCount() - 1)) turnPage("prev");
    else turnPage(onRight ? "next" : "prev");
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
  // 1ページずつの表示（縦向きの画面）では、白紙がそのまま1ページとして見えてしまうので入れない。
  const needsBlankLeaf = !single && (5 + memories.length + messagePages.length) % 2 === 1;
  const myPhotos = detail.bouquet.filter((p) => p.uploadedBy.id === viewer?.id);
  const myRemaining = Math.max(
    0,
    Math.min(MAX_BOUQUET_PER_VIEWER - myPhotos.length, MAX_BOUQUET_UPLOADS - detail.bouquet.length),
  );

  return (
    <main className="album-page" onClickCapture={onAnyClickCapture}>
      <div className="album-menu" ref={menuRef} data-open="false">
        <Link to="/albums" className="album-menu-button">
          ライブラリに戻る
        </Link>
      </div>

      <section className="album-main" onPointerDown={onBookPointerDown} onClick={onBookClick}>
        <div className="book-area" style={{ width: single ? pageWidth : pageWidth * 2 }}>
          <div className="book-shift" ref={shiftRef}>
            <HTMLFlipBook
              ref={bookRef}
              width={pageWidth}
              height={pageHeight}
              sizing="responsive"
              // 本の幅が minWidth の2倍より狭いと1ページ表示、広いと見開きになる。
              minWidth={single ? pageWidth : Math.floor(pageWidth / 2)}
              maxWidth={pageWidth}
              minHeight={1}
              maxHeight={pageHeight}
              usePortrait={true}
              autoSize={true}
              hardCovers={true}
              flippingTime={1000}
              drawShadow={true}
              maxShadowOpacity={0.3}
              foldCornerOnHover={false}
              pointerInput={NO_POINTER_INPUT}
              useKeyboard={false}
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
                  myRemaining={myRemaining}
                  onOpenPicker={() => {
                    setNotice("");
                    setPickerOpen(true);
                  }}
                />
              </div>

              {/* 6. Special Thanks */}
              <div className="album-leaf">
                <ThanksPage pageNumber={specialThanksPage} />
              </div>

              {/* 見開きで裏表紙が1枚で閉じるよう、ページ数が奇数のときは白紙を1枚はさむ。 */}
              {/* 条件式で false を渡すと、ライブラリがそれも1ページと数えて裏表紙が白紙になるため、配列で渡す。 */}
              {(needsBlankLeaf ? ["blank"] : []).map((key) => (
                <div className="album-leaf" key={key}>
                  <div className="album-leaf-inner blank-leaf" />
                </div>
              ))}

              {/* 7. 裏表紙 */}
              <div className="album-leaf">
                <BackCoverPage />
              </div>
            </HTMLFlipBook>
          </div>
        </div>
      </section>

      {openMessage && <MessageDialog message={openMessage} onClose={closeMessage} />}

      {pickerOpen && (
        <BouquetPicker
          photos={myPhotos}
          remaining={myRemaining}
          busy={uploading}
          notice={notice}
          onAdd={addPhotos}
          onReplace={replacePhoto}
          onRemove={removePhoto}
          onClose={closePicker}
        />
      )}
    </main>
  );
}

export default AlbumPage;
