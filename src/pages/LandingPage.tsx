import { Link, useNavigate } from "react-router-dom";
import SiteHeader from "../components/SiteHeader";
import "./LegalPage.css";

//コンポーネントの定義
function LandingPage() {
  const navigate = useNavigate();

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

          {/* トップはログイン必須のため、常にプロジェクト一覧へ */}
          <button type="button" className="open-button" onClick={() => navigate("/albums")}>
            <span>マイプロジェクトへ</span>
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
