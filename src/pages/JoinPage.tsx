import { useEffect, useState, type FormEvent } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { joinAlbum } from "../api/albums";
import { errorMessage } from "../api/client";
import { pendingInvite } from "../auth/AuthContext";
import SiteHeader from "../components/SiteHeader";

/** 招待リンク（/join?code=XXXX）または招待コードの入力でプロジェクトに参加する。 */
function JoinPage() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [code, setCode] = useState(params.get("code") ?? pendingInvite.get());
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    // この画面で入力済みのため、一覧画面から再度ここへ戻されないようにする。
    // （ログイン前に招待リンクを開いた場合のコード保持は RequireLogin が行う）
    pendingInvite.clear();
  }, []);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      const result = await joinAlbum(code.trim());
      pendingInvite.clear();
      navigate(`/albums/${result.album.id}`, { replace: true });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="app-page">
      <SiteHeader />
      <section className="panel narrow">
        <p className="eyebrow">YOU ARE INVITED</p>
        <h1 className="page-title">プロジェクトに参加</h1>
        <form className="form" onSubmit={submit}>
          <label className="field">
            <span>招待コード</span>
            <input
              value={code}
              placeholder="例：AB23CD45"
              autoComplete="off"
              required
              onChange={(e) => setCode(e.target.value)}
            />
          </label>
          {error && <p className="form-error">{error}</p>}
          <button type="submit" className="primary-button" disabled={submitting}>
            {submitting ? "確認しています…" : "参加する"}
          </button>
        </form>
      </section>
    </main>
  );
}

export default JoinPage;
