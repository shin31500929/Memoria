import HTMLFlipBook from '@gullabs/react-flipbook'
import './AlbumPage.css'

// Propsの型定義
type AlbumPageProps = {
  onBack: () => void
}

function AlbumPage({ onBack }: AlbumPageProps) {
  return (
    <main className="album-page">
      <header className="album-header">
        <button
          type="button"
          className="album-brand"
          onClick={onBack}
        >
          memoria<span>.</span>
        </button>

        <p>OUR MEMORY ALBUM</p>
      </header>

      <section className="album-main">
        <div className="album-heading">
          <span className="album-eyebrow">
            A COLLECTION OF MEMORIES
          </span>

          <h1>Our Memories</h1>

          <p>
            一緒に過ごした日々を、もう一度。
          </p>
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
    previous: '前のページ',
    next: '次のページ',
  }}
  pageBackground="#f8f3e9"
  className="memory-book"
>
            {/* 1. 表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner cover">
                <span className="cover-small">
                  A COLLECTION OF
                </span>

                <h2>Memoria</h2>

                <div className="cover-decoration">✳</div>

                <p>OUR PRECIOUS DAYS</p>

                <span className="cover-year">
                  2026 — 2027
                </span>
              </div>
            </div>

            {/* 2. Introduction */}
            <div className="album-leaf">
              <div className="album-leaf-inner introduction">
                <span className="page-number">01</span>

                <span className="section-label">
                  INTRODUCTION
                </span>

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

                <span className="page-footer">
                  WITH LOVE, ALWAYS.
                </span>
              </div>
            </div>

            {/* 3. 表示テストページ */}
            <div className="album-leaf">
              <div className="album-leaf-inner memory-content">
                <span className="page-number">02</span>

                <span className="section-label">
                  DISPLAY TEST
                </span>

                <h2>Test Page</h2>

                <p className="memory-description">
                  アルバムの表示テストです。
                </p>
              </div>
            </div>

            {/* 4. Messages */}
            <div className="album-leaf">
              <div className="album-leaf-inner messages-content">
                <span className="page-number">03</span>

                <span className="section-label">
                  MESSAGES
                </span>

                <h2>Words from everyone.</h2>

                <div className="letter">
                  <span>DEAR YOU,</span>

                  <p>
                    一緒に過ごした時間は、
                    <br />
                    私にとって大切な宝物です。
                  </p>

                  <p>
                    たくさんの思い出をありがとう。
                    <br />
                    これからも自分らしく、
                    <br />
                    素敵な毎日を過ごしてください。
                  </p>

                  <p className="letter-sign">
                    With gratitude.
                  </p>
                </div>
              </div>
            </div>

            {/* 5. Special Thanks */}
            <div className="album-leaf">
              <div className="album-leaf-inner thanks-content">
                <span className="page-number">04</span>

                <span className="section-label">
                  SPECIAL THANKS
                </span>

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

                <span className="thanks-footer">
                  OUR STORY CONTINUES.
                </span>
              </div>
            </div>

            {/* 6. 裏表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner back-cover">
                <div className="back-cover-decoration">
                  ✳
                </div>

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
  )
}

export default AlbumPage
