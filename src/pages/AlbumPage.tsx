import { useState } from 'react'
import HTMLFlipBook, {              //ページをめくる機能を持つコンポーネント
  type BookSnapshot,                //本の現在の状態を表す型
} from '@gullabs/react-flipbook'
import './AlbumPage.css'            //アルバム画面のデザイン

//Propsの型定義
type AlbumPageProps = {
    onBack: () => void
}

function AlbumPage({onBack}: AlbumPageProps) {
//useState：アルバムの状態管理
  const [bookState, setBookState] = useState<{
    page: number
    pageCount: number
  } | null>(null)

//syncBookState：関数の定義
  const syncBookState = (snapshot: BookSnapshot) => {
    setBookState({
      page: snapshot.page,
      pageCount: snapshot.pageCount,
    })
  }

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

        <div className="book-area">
<HTMLFlipBook
  width={320}
  height={460}
  sizing="responsive"   //レスポンシブ対応
  minWidth={280}
  maxWidth={640}
  minHeight={400}
  maxHeight={760}
  usePortrait={true}        //縦向き表示
  autoSize={true}           //サイズの自動調整
  hardCovers={true}
  flippingTime={1000}       //ページめくりの時間(ミリ秒）
  drawShadow={true}         //影の描画
  maxShadowOpacity={0.3}    //影の最大不透明度
  foldCornerOnHover={true}  //ホバー時にページの角を折る表現
  allowTouchScroll={false}  //タッチ操作によるスクロールを許可しない設定
  controls="visible"
  controlLabels={{
    previous: '前のページ',
    next: '次のページ',
  }}
  pageBackground="#f8f3e9"
  onLoaded={syncBookState}
  onPageChange={syncBookState}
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

            {/* 3. Memories 01 */}
            <div className="album-leaf">
              <div className="album-leaf-inner memory-content">
                <span className="page-number">02</span>

                <span className="section-label">
                  CHAPTER 01
                </span>

                <h2>Our Beginning</h2>

                <div className="memory-photo photo-one">
                  <span>PHOTO 01</span>
                </div>

                <p className="photo-caption">
                  The beginning of our story.
                </p>

                <p className="memory-description">
                  すべてはここから始まった。
                  <br />
                  忘れられない最初の一日。
                </p>
              </div>
            </div>

            {/* 4. Memories 02 */}
            <div className="album-leaf">
              <div className="album-leaf-inner memory-content">
                <span className="page-number">03</span>

                <span className="section-label">
                  CHAPTER 02
                </span>

                <h2>Special Days</h2>

                <div className="memory-photo photo-two">
                  <span>PHOTO 02</span>
                </div>

                <p className="photo-caption">
                  Moments worth remembering.
                </p>

                <p className="memory-description">
                  笑い合った日も、
                  <br />
                  一緒に挑戦した日も。
                </p>
              </div>
            </div>

            {/* 5. Memories 03 */}
            <div className="album-leaf">
              <div className="album-leaf-inner memory-content">
                <span className="page-number">04</span>

                <span className="section-label">
                  CHAPTER 03
                </span>

                <h2>Until We Meet Again</h2>

                <div className="memory-photo photo-three">
                  <span>PHOTO 03</span>
                </div>

                <p className="photo-caption">
                  The memories stay with us.
                </p>

                <p className="memory-description">
                  それぞれの道へ進んでも、
                  <br />
                  この時間はずっと変わらない。
                </p>
              </div>
            </div>

            {/* 6. Messages */}
            <div className="album-leaf">
              <div className="album-leaf-inner messages-content">
                <span className="page-number">05</span>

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

            {/* 7. Special Thanks */}
            <div className="album-leaf">
              <div className="album-leaf-inner thanks-content">
                <span className="page-number">06</span>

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

            {/* 8. 裏表紙 */}
            <div className="album-leaf">
              <div className="album-leaf-inner back-cover">
                <div className="back-cover-decoration">
                  ✳
                </div>

                <p>THE END OF THIS BOOK</p>
                <h2>Forever<br />in our hearts.</h2>

                <span>MEMORIA · 2027</span>
              </div>
            </div>
          </HTMLFlipBook>
        </div>

        {/* 条件演算子：ページ情報の表示 */}
        <div className="album-status">
          <span>
            {bookState
              ? `PAGE ${bookState.page + 1} / ${bookState.pageCount}`
              : 'OPENING THE ALBUM...'}
          </span>
          <span>DRAG THE CORNER TO TURN</span>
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
