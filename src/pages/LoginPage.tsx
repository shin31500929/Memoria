import { Link, Navigate, useLocation, useSearchParams } from "react-router-dom";
import { startGoogleLogin } from "../api/client";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";

const errorMessages: Record<string, string> = {
  oauth_failed: "Googleでのログインがキャンセルされたか、失敗しました。",
  invalid_oauth_state: "ログインの有効期限が切れました。もう一度お試しください。",
  invalid_id_token: "Googleアカウントを確認できませんでした。もう一度お試しください。",
  internal_error: "エラーが発生しました。時間をおいて再度お試しください。",
};

function LoginPage() {
  const { status } = useAuth();
  const [params] = useSearchParams();
  const location = useLocation();
  const error = params.get("error");

  if (status === "authenticated") {
    const from = (location.state as { from?: string } | null)?.from;
    return <Navigate to={from ?? "/albums"} replace />;
  }

  return (
    <main className="app-page">
      <SiteHeader />
      <section className="panel narrow">
        <p className="eyebrow">WELCOME TO MEMORIA</p>
        <h1 className="page-title">ログイン</h1>
        <p className="muted">
          Googleアカウントでログインします。はじめての方は、ログイン後にユーザー名を登録します。
        </p>
        {error && <p className="form-error">{errorMessages[error] ?? errorMessages.internal_error}</p>}
        <button type="button" className="primary-button" onClick={startGoogleLogin}>
          Googleでログイン
        </button>
        <p className="muted small">
          ログインすると、<Link to="/terms">利用規約</Link>と<Link to="/privacy">プライバシーポリシー</Link>
          に同意したものとみなされます。
        </p>
      </section>
    </main>
  );
}

export default LoginPage;
