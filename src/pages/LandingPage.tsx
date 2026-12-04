
import '../App.css'

type LandingPageProps = {
  onOpenAlbum: () => void
}

function LandingPage({ onOpenAlbum }: LandingPageProps) {
  return (
    <main className="landing">
      <header className="header">
        <a href="#" className="brand">
          memoria<span>.</span>
        </a>

        <span className="header-caption">
          A COLLECTION OF MEMORIES
        </span>
      </header>

      <section className="hero">
        <div className="hero-content">
          <p className="eyebrow">
            TO THE DAYS WE SHARED
          </p>

          <h1>
            Every moment,
            <br />
            <span>becomes a memory.</span>
          </h1>

          <p className="description">
            何気ない日々も、忘れたくない瞬間も。
            <br />
            私たちが一緒に過ごした時間を、一冊の本に。
          </p>

          <button
            type="button"
            className="open-button"
            onClick={onOpenAlbum}
          >
            <span>アルバムをひらく</span>
            <span className="arrow">→</span>
          </button>
        </div>

        <div className="hero-visual">
          <div className="photo-frame">
            <div className="photo-placeholder">
              <span className="photo-label">
                OUR MEMORIES
              </span>
              <span className="photo-symbol">✳</span>
              <span className="photo-date">
                2026 — 2027
              </span>
            </div>

            <p className="photo-caption">
              The days we will never forget.
            </p>
          </div>

          <span className="decor decor-one">✳</span>
          <span className="decor decor-two">✦</span>
        </div>

        <span className="vertical-text">
          A BOOK OF OUR MEMORIES
        </span>
      </section>

      <footer className="footer">
        <span>MADE WITH MEMORIES</span>
        <span>FOREVER IN OUR HEARTS</span>
      </footer>
    </main>
  )
}

export default LandingPage
