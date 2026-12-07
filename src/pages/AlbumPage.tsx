import HTMLFlipBook from "@gullabs/react-flipbook";
import "./AlbumPage.css";

import { albums, memories, messages } from "../data";

import MemoryPage from "../features/gallery/MemoryPage";
import MessagePage from "../features/messages/MessagePage";

// Propsの型定義
type AlbumPageProps = {
  albumId: string;
  onBack: () => void;
};

function AlbumPage({ albumId, onBack }: AlbumPageProps) {
  // 表示するアルバムを取得
  const album = albums.find((item) => item.id === albumId);

  if (!album) {
    throw new Error("Album not found.");
  }

  // アルバムに所属するMemoryを取得して表示順に並べ替える
  const albumMemories = memories
    .filter((memory) => memory.albumId === album.id)
    .sort((a, b) => a.sortOrder - b.sortOrder);

  // アルバムに所属するMessageを取得して表示順に並べ替える
  const albumMessages = messages
    .filter((message) => message.albumId === album.id)
    .sort((a, b) => a.sortOrder - b.sortOrder);

  // 各セクションの開始ページ番号
  const firstMemoryPage = 2;
  const firstMessagePage = firstMemoryPage + albumMemories.length;
  const specialThanksPage = firstMessagePage + albumMessages.length;

  return (
    <main className="album-page">
      <header className="album-header">
        <button type="button" className="album-brand" onClick={onBack}>
          memoria<span>.</span>
        </button>

        <p>OUR MEMORY ALBUM</p>
      </header>

      <section className="album-main">
        <div className="album-heading">
          <span className="album-eyebrow">A COLLECTION OF MEMORIES</span>
          <h1>{album.title}</h1>
          <p>{album.description}</p>
        </div>

        {/* FlipBookを使わない一時的な表示テスト */}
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

                <h2>Memoria</h2>

                <div className="cover-decoration">✳</div>

                <p>OUR PRECIOUS DAYS</p>

                <span className="cover-year">2026 — 2027</span>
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

                <p>
                  いつかこのページを開いたとき、
                  <br />
                  あの日の笑顔を思い出せますように。
                </p>

                <span className="page-footer">WITH LOVE, ALWAYS.</span>
              </div>
            </div>

            {/* 3. Memories */}
            {albumMemories.map((memory, index) => (
              <div className="album-leaf" key={memory.id}>
                <MemoryPage
                  memory={memory}
                  pageNumber={firstMemoryPage + index}
                />
              </div>
            ))}

            {/* 4. Messages */}
            {albumMessages.map((message, index) => (
              <div className="album-leaf" key={message.id}>
                <MessagePage
                  message={message}
                  pageNumber={firstMessagePage + index}
                />
              </div>
            ))}

            {/* 5. Special Thanks */}
            <div className="album-leaf">
              <div className="album-leaf-inner thanks-content">
                <span className="page-number">
                  {String(specialThanksPage).padStart(2, "0")}
                </span>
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

            {/* 6. 裏表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner back-cover">
                <div className="back-cover-decoration">✳</div>

                <p>THE END OF THIS BOOK</p>

                <h2>
                  Forever
                  <br />
                  in our hearts.
                </h2>

                <span>MEMORIA · 2027</span>
              </div>
            </div>
          </HTMLFlipBook>
        </div>

        {/* 表示テスト用ステータス */}
        <div className="album-status">
          <span>DISPLAY TEST</span>
          <span>MEMORIA</span>
        </div>
      </section>

      <footer className="album-footer">
        <span>MADE WITH MEMORIES</span>
        <span>MEMORIA © 2027</span>
      </footer>
    </main>
  );
}

export default AlbumPage;
