import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { updateAccount } from "../api/albums";
import { ApiError, errorMessage } from "../api/client";
import { useAuth } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";

/** アカウント設定：アカウントのユーザー名を変更する。 */
function AccountPage() {
  const { viewer, reload } = useAuth();
  const [username, setUsername] = useState(viewer?.username ?? "");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const save = async (e: FormEvent) => {
    e.preventDefault();
    setNotice("");
    setError("");
    setSaving(true);
    try {
      await updateAccount(username.trim());
      await reload();
      setNotice("ユーザー名を変更しました。");
    } catch (err) {
      setError(
        err instanceof ApiError && err.code === "USERNAME_TAKEN"
          ? "このユーザー名はすでに使われています。"
          : errorMessage(err),
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <main className="app-page">
      <SiteHeader />
      <section className="panel narrow">
        <p className="eyebrow">ACCOUNT</p>
        <h1 className="page-title">アカウント設定</h1>
        <form className="form" onSubmit={save}>
          <label className="field">
            <span>ユーザー名（30文字まで）</span>
            <input value={username} maxLength={30} required onChange={(e) => setUsername(e.target.value)} />
          </label>
          <p className="muted small">
            アルバムに参加するときは、このユーザー名が名前の初期値になります（ゲスト・ホストとして招待された場合は招待された名前）。アルバムでは参加時に決めた名前が表示されます。
          </p>
          {notice && <p className="album-notice">{notice}</p>}
          {error && <p className="form-error">{error}</p>}
          <div className="form-actions">
            <button
              type="submit"
              className="primary-button small"
              disabled={saving || !username.trim() || username.trim() === viewer?.username}
            >
              {saving ? "保存しています…" : "保存する"}
            </button>
            <Link to="/albums" className="text-button">
              マイプロジェクトへ戻る
            </Link>
          </div>
        </form>
      </section>
    </main>
  );
}

export default AccountPage;
