import HTMLFlipBook from "@gullabs/react-flipbook";
import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import "./AlbumPage.css";

import { addBouquetPhoto, deleteBouquetPhoto, getAlbum, leaveAlbum } from "../api/albums";
import { ApiError, errorMessage } from "../api/client";
import { preparePhoto } from "../api/photo";
import type { AlbumDetail, Message } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";
import BouquetPage from "../features/bouquet/BouquetPage";
import { useBouquet } from "../features/bouquet/useBouquet";
import MemoryPage from "../features/gallery/MemoryPage";
import MessageCardsPage, { MESSAGE_CARDS_PER_PAGE } from "../features/messages/MessageCardsPage";
import MessageDialog from "../features/messages/MessageDialog";

/** 1人が花束に追加できる写真の上限（バックエンドと同じ値）。 */
const MAX_BOUQUET_PER_VIEWER = 10;

function yearRange(detail: AlbumDetail): string {
  const years = detail.memories.map((m) => Number(m.date.slice(0, 4))).filter(Boolean);
  if (years.length === 0) {
    return String(new Date(detail.album.createdAt).getFullYear());
  }
  const min = Math.min(...years);
  const max = Math.max(...years);
  return min === max ? String(min) : `${min} — ${max}`;
}

function AlbumPage() {
  const { albumId = "" } = useParams();
  const navigate = useNavigate();
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const [error, setError] = useState("");
  const [uploading, setUploading] = useState(false);
  const [notice, setNotice] = useState("");
  const { viewer } = useAuth();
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

  const bouquet = useBouquet(detail?.bouquet ?? [], detail?.album.title ?? "");

  const addPhoto = async (file: File) => {
    setNotice("");
    setUploading(true);
    try {
      const photo = await addBouquetPhoto(albumId, await preparePhoto(file));
      setDetail((d) => (d ? { ...d, bouquet: [...d.bouquet, photo] } : d));
      setNotice("花束に写真を追加しました。");
    } catch (err) {
      setNotice(err instanceof ApiError || !(err instanceof Error) ? errorMessage(err) : err.message);
    } finally {
      setUploading(false);
    }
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
          {album.description && <p>{album.description}</p>}
          <div className="album-toolbar">
            <Link to="/albums" className="text-button">
              ← マイプロジェクト
            </Link>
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
          <HTMLFlipBook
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
            controls="visible"
            controlLabels={{
              previous: "前のページ",
              next: "次のページ",
            }}
            pageBackground="#f8f3e9"
            className="memory-book"
          >
            {/* 1. 表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner cover">
                <span className="cover-small">A COLLECTION OF</span>
                <h2>{album.title}</h2>
                <div className="cover-decoration">✳</div>
                <p>OUR PRECIOUS DAYS</p>
                <span className="cover-year">{yearRange(detail)}</span>
              </div>
            </div>

            {/* 2. Introduction */}
            <div className="album-leaf">
              <div className="album-leaf-inner introduction">
                <span className="page-number">01</span>
                <span className="section-label">INTRODUCTION</span>
                <h2>
                  To the days
                  <br />
                  we shared.
                </h2>
                <div className="small-divider" />
                {album.description ? (
                  <p className="introduction-text">{album.description}</p>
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
                imageUrl={bouquet.imageUrl}
                rendering={bouquet.rendering}
                photoCount={detail.bouquet.length}
                uploading={uploading}
                canUpload={myPhotoCount < MAX_BOUQUET_PER_VIEWER}
                onSelectPhoto={addPhoto}
                onDownload={bouquet.download}
              />
            </div>

            {/* 6. Special Thanks */}
            <div className="album-leaf">
              <div className="album-leaf-inner thanks-content">
                <span className="page-number">{String(specialThanksPage).padStart(2, "0")}</span>
                <span className="section-label">SPECIAL THANKS</span>
                <div className="thanks-symbol">✳</div>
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
            </div>

            {/* 7. 裏表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner back-cover">
                <div className="back-cover-decoration">✳</div>
                <p>THE END OF THIS BOOK</p>
                <h2>
                  Forever
                  <br />
                  in our hearts.
                </h2>
                <span>MEMORIA</span>
              </div>
            </div>
          </HTMLFlipBook>
        </div>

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
