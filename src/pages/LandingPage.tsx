import { Link, useNavigate } from "react-router-dom";
import { startGoogleLogin } from "../api/client";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";
import "./LegalPage.css";

//コンポーネントの定義
function LandingPage() {
  const { status } = useAuth();
  const navigate = useNavigate();
  const loggedIn = status === "authenticated";

  return (
    <main className="landing">
      <SiteHeader />

      <section className="hero">
        <div className="hero-content">
          <p className="eyebrow">TO THE DAYS WE SHARED</p>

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

          {/* ログイン済みならプロジェクト一覧へ、未ログインならGoogleログインへ */}
          <button
            type="button"
            className="open-button"
            disabled={status === "loading"}
            onClick={() => (loggedIn ? navigate("/albums") : startGoogleLogin())}
          >
            <span>{loggedIn ? "マイプロジェクトへ" : "Googleではじめる"}</span>
            <span className="arrow">→</span>
          </button>

          <ol className="landing-steps">
            <li>
              <strong>つくる</strong>
              <span>プロジェクトを作成して、写真とメッセージでアルバムを編集</span>
            </li>
            <li>
              <strong>招待する</strong>
              <span>招待コードを送って、大切な人をアルバムに招待</span>
            </li>
            <li>
              <strong>花束にする</strong>
              <span>みんなの写真が最後のページで一つの花束に</span>
            </li>
          </ol>
        </div>

        <div className="hero-visual">
          <div className="photo-frame">
            <div className="photo-placeholder">
              <span className="photo-label">OUR MEMORIES</span>
              <span className="photo-symbol">✳</span>
              <span className="photo-date">2026 — 2027</span>
            </div>

            <p className="photo-caption">The days we will never forget.</p>
          </div>

          <span className="decor decor-one">✳</span>
          <span className="decor decor-two">✦</span>
        </div>

        <span className="vertical-text">A BOOK OF OUR MEMORIES</span>
      </section>

      <footer className="footer">
        <span>MADE WITH MEMORIES</span>
        <nav className="legal-links">
          <Link to="/terms">利用規約</Link>
          <Link to="/privacy">プライバシーポリシー</Link>
        </nav>
      </footer>
    </main>
  );
}

export default LandingPage;
